package deepfake

import (
	"context"
	"fmt"
	"math"

	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/eventdata"
	"github.com/trustlayer/trustlayeros/internal/mlclient"
)

// voiceWindow is one scored slice of a call. The call keeps the max clone score.
type voiceWindow struct {
	feats []float64
	pcm   []float64
	b64   string
	rate  int
	hit   bool
}

func takeVoice(ev *domain.Event, rate int) voiceWindow {
	w := voiceWindow{rate: rate}
	if ev == nil || ev.Data == nil {
		return w
	}
	if feat := eventdata.Floats(ev.Data["ml_features"]); len(feat) > 0 {
		w.feats = feat
		w.hit = true
	}
	if wav, ok := eventdata.String(ev.Data["audio_b64"]); ok && wav != "" {
		w.b64 = wav
		w.hit = true
	}
	if pcm := eventdata.Floats(ev.Data["audio_pcm"]); len(pcm) > 0 {
		w.pcm = pcm
		w.hit = true
	}
	if n, ok := eventdata.Float(ev.Data["sample_rate"]); ok && n >= 8000 {
		w.rate = int(n)
	}
	return w
}

// Evaluate computes a deepfake / replay / voice-clone probability for the session.
// Client-supplied authenticity probabilities are ignored unless server_scored=true
// (written by the API after ML annotation).
func Evaluate(ctx context.Context, session *domain.Session, events []*domain.Event, client *mlclient.Client) domain.DeepfakeResult {
	if client == nil {
		client = mlclient.New("")
	}
	sessionID := ""
	if session != nil {
		sessionID = session.ID
	}

	var (
		maxDeepfakeProb  float64
		replayRisk       float64
		voiceClone       float64
		mlCalled         bool
		voiceScored      bool
		reasons          []string
		videoFeat        []float64
		audioFeat        []float64
		sampleRate       int
		voiceWindows     []voiceWindow
		imageB64         string
		audioB64         string
		referenceB64     string
		livenessPassed   *bool
		hasMediaEvidence bool
		faceMatch        *float64
	)

	for _, ev := range events {
		if ev.Data == nil {
			continue
		}
		serverScored, _ := ev.Data["server_scored"].(bool)
		if status, ok := eventdata.String(ev.Data["ml_status"]); ok {
			switch status {
			case "unavailable":
				reasons = append(reasons, "ml_unavailable_or_unscored")
			case "unscored":
				reasons = append(reasons, "ml_unavailable_or_unscored")
			}
		}

		switch ev.Type {
		case domain.EventTypeDeepfakeDetected:
			if serverScored {
				if prob, ok := eventdata.Float(ev.Data["probability"]); ok {
					maxDeepfakeProb = math.Max(maxDeepfakeProb, prob)
					mlCalled = true
					reasons = append(reasons, "deepfake_event")
				}
			} else {
				reasons = append(reasons, "client_deepfake_score_ignored")
			}
			if feat := eventdata.Floats(ev.Data["ml_features"]); len(feat) > 0 {
				videoFeat = feat
				hasMediaEvidence = true
			}

		case domain.EventTypeFaceFrame, domain.EventTypeFaceMatchCompleted:
			if feat := eventdata.Floats(ev.Data["ml_features"]); len(feat) > 0 {
				videoFeat = feat
				hasMediaEvidence = true
			}
			if img, ok := eventdata.String(ev.Data["image_b64"]); ok && img != "" {
				imageB64 = img
				hasMediaEvidence = true
			}
			if serverScored {
				if prob, ok := eventdata.Float(ev.Data["deepfake_probability"]); ok {
					maxDeepfakeProb = math.Max(maxDeepfakeProb, prob)
					mlCalled = true
					reasons = append(reasons, "stored_frame_score")
				}
				if rr, ok := eventdata.Float(ev.Data["replay_risk"]); ok {
					replayRisk = math.Max(replayRisk, rr)
				}
			}

		case domain.EventTypeVoiceLiveness, domain.EventTypeVoiceVerified:
			if feat := eventdata.Floats(ev.Data["ml_features"]); len(feat) > 0 {
				audioFeat = feat
				hasMediaEvidence = true
			}
			if wav, ok := eventdata.String(ev.Data["audio_b64"]); ok && wav != "" {
				audioB64 = wav
				hasMediaEvidence = true
			}
			if pcm := eventdata.Floats(ev.Data["audio_pcm"]); len(pcm) > 0 {
				hasMediaEvidence = true
			}
			if n, ok := eventdata.Float(ev.Data["sample_rate"]); ok && n >= 8000 {
				sampleRate = int(n)
			}
			voiceWindows = append(voiceWindows, takeVoice(ev, sampleRate))
			if serverScored {
				if prob, ok := eventdata.Float(ev.Data["clone_probability"]); ok {
					voiceClone = math.Max(voiceClone, prob)
					mlCalled = true
				}
			}

		case domain.EventTypeVoiceCloneRisk:
			if serverScored {
				if prob, ok := eventdata.Float(ev.Data["probability"]); ok {
					voiceClone = math.Max(voiceClone, prob)
					reasons = append(reasons, "voice_clone_signal")
				}
				if prob, ok := eventdata.Float(ev.Data["clone_probability"]); ok {
					voiceClone = math.Max(voiceClone, prob)
					mlCalled = true
				}
			} else if _, ok := eventdata.Float(ev.Data["probability"]); ok {
				reasons = append(reasons, "client_voice_score_ignored")
			}
			if feat := eventdata.Floats(ev.Data["ml_features"]); len(feat) > 0 {
				audioFeat = feat
				hasMediaEvidence = true
			}
			if pcm := eventdata.Floats(ev.Data["audio_pcm"]); len(pcm) > 0 {
				hasMediaEvidence = true
			}
			if wav, ok := eventdata.String(ev.Data["audio_b64"]); ok && wav != "" {
				audioB64 = wav
				hasMediaEvidence = true
			}
			if n, ok := eventdata.Float(ev.Data["sample_rate"]); ok && n >= 8000 {
				sampleRate = int(n)
			}
			voiceWindows = append(voiceWindows, takeVoice(ev, sampleRate))

		case domain.EventTypeFaceReference:
			if img, ok := eventdata.String(ev.Data["image_b64"]); ok && img != "" {
				referenceB64 = img
				hasMediaEvidence = true
			}

		case domain.EventTypeLivenessPassed, domain.EventTypeLivenessFailed:
			// Only credit server ML annotation — never the event type alone.
			if serverScored {
				if p, ok := ev.Data["liveness_passed"].(bool); ok {
					livenessPassed = &p
					if !p {
						reasons = append(reasons, "liveness_failed")
					}
				} else if ev.Type == domain.EventTypeLivenessFailed {
					v := false
					livenessPassed = &v
					reasons = append(reasons, "liveness_failed")
				}
			} else if ev.Type == domain.EventTypeLivenessFailed {
				v := false
				livenessPassed = &v
				reasons = append(reasons, "liveness_failed")
			} else {
				reasons = append(reasons, "client_liveness_ignored")
			}
		}
	}

	if len(videoFeat) > 0 || len(audioFeat) > 0 || imageB64 != "" || audioB64 != "" {
		if resp, err := client.Deepfake(ctx, mlclient.DeepfakeRequest{
			SessionID:     sessionID,
			VideoFeatures: videoFeat,
			AudioFeatures: audioFeat,
			ImageB64:      imageB64,
			AudioB64:      audioB64,
		}); err == nil && resp != nil {
			maxDeepfakeProb = math.Max(maxDeepfakeProb, resp.DeepfakeProbability)
			replayRisk = math.Max(replayRisk, resp.ReplayRisk)
			reasons = append(reasons, resp.Reasons...)
			mlCalled = true
		} else {
			reasons = append(reasons, "ml_deepfake_unavailable")
		}
	}

	scoredAWindow := false
	for _, w := range voiceWindows {
		if !w.hit {
			continue
		}
		scoredAWindow = true
		resp, err := client.Voice(ctx, mlclient.VoiceRequest{
			SessionID:     sessionID,
			AudioFeatures: w.feats,
			AudioB64:      w.b64,
			AudioPCM:      w.pcm,
			SampleRate:    w.rate,
		})
		if err != nil || resp == nil {
			reasons = append(reasons, "ml_voice_unavailable")
			continue
		}
		voiceClone = math.Max(voiceClone, resp.CloneProbability)
		reasons = append(reasons, resp.Reasons...)
		mlCalled = true
		if resp.Implementation == "onnx-voice" {
			voiceScored = true
		}
		if resp.Implementation == "heuristic-spectral" {
			reasons = append(reasons, "voice_model_missing")
		}
	}
	if scoredAWindow && !voiceScored {
		reasons = append(reasons, "voice_model_missing")
	}

	if motion := lastLivenessMotion(events); motion != nil {
		passedClient := false
		if livenessPassed != nil {
			passedClient = *livenessPassed
		}
		if resp, err := client.Liveness(ctx, mlclient.LivenessRequest{
			SessionID:     sessionID,
			Challenge:     motion.challenge,
			Motion:        motion.data,
			VideoFeatures: videoFeat,
			PassedClient:  passedClient,
			ImageB64:      imageB64,
		}); err == nil && resp != nil {
			replayRisk = math.Max(replayRisk, resp.ReplayRisk)
			reasons = append(reasons, resp.Reasons...)
			p := resp.Passed
			livenessPassed = &p
			if !resp.Passed {
				maxDeepfakeProb = math.Max(maxDeepfakeProb, 0.55)
			}
			mlCalled = true
			if !resp.Passed || containsReason(resp.Reasons, "no_face") || containsReason(resp.Reasons, "single_frame_replay") {
				p := false
				livenessPassed = &p
				maxDeepfakeProb = math.Max(maxDeepfakeProb, 0.55)
			}
			if !resp.FaceFound && imageB64 != "" {
				reasons = append(reasons, "no_face")
				p := false
				livenessPassed = &p
			}
		} else {
			reasons = append(reasons, "ml_liveness_unavailable")
		}
	}

	if referenceB64 != "" && imageB64 != "" {
		if resp, err := client.FaceMatch(ctx, mlclient.FaceMatchRequest{
			SessionID:    sessionID,
			ReferenceB64: referenceB64,
			ProbeB64:     imageB64,
		}); err == nil && resp != nil {
			reasons = append(reasons, resp.Reasons...)
			mlCalled = true
			if !resp.FaceFound {
				reasons = append(reasons, "no_face")
				v := false
				livenessPassed = &v
				maxDeepfakeProb = math.Max(maxDeepfakeProb, 0.6)
			} else if resp.Similarity != nil {
				sim := math.Round(*resp.Similarity*1000) / 1000
				faceMatch = &sim
				if resp.Matched != nil && *resp.Matched {
					reasons = append(reasons, fmt.Sprintf("face_match_%.2f", sim))
				} else {
					reasons = append(reasons, "face_mismatch")
					maxDeepfakeProb = math.Max(maxDeepfakeProb, 0.55)
				}
			}
		}
	}

	if !mlCalled {
		maxDeepfakeProb = heuristicEstimate(events)
		if maxDeepfakeProb > 0.2 {
			reasons = append(reasons, "heuristic_media_estimate")
		}
	}

	if virtualCamera(events) {
		replayRisk = math.Max(replayRisk, 0.8)
		reasons = append(reasons, "virtual_camera")
		maxDeepfakeProb = math.Max(maxDeepfakeProb, 0.7)
	}
	static, screen := injectionCues(events)
	if static {
		replayRisk = math.Max(replayRisk, 0.84)
		reasons = append(reasons, "static_frames")
	}
	if screen {
		replayRisk = math.Max(replayRisk, 0.75)
		reasons = append(reasons, "screen_replay")
	}
	scores := frameScores(events)
	delta := temporalDelta(events)
	minFlow, sawFlow, frameCount := flowWindow(events)
	temporal := math.Max(temporalRisk(scores, delta), frozenFlowRisk(minFlow, sawFlow, frameCount))
	if temporal >= 0.45 {
		reasons = append(reasons, "temporal_risk")
		if sawFlow && frameCount >= 2 && minFlow < 0.02 {
			reasons = append(reasons, "frozen_photo")
		}
		maxDeepfakeProb = math.Max(maxDeepfakeProb, temporal)
	}
	lip := lipSyncRisk(maxDeepfakeProb, voiceClone)
	if lip >= 0.35 {
		reasons = append(reasons, "lip_sync_heuristic")
		maxDeepfakeProb = math.Max(maxDeepfakeProb, lip*0.9)
	}
	mouth, audio, sawSync := syncEnergies(events)
	av := avSyncRisk(mouth, audio, sawSync)
	if av >= 0.45 {
		reasons = append(reasons, "av_sync")
		maxDeepfakeProb = math.Max(maxDeepfakeProb, av*0.9)
	}
	var speaker *float64
	if sim := matchSpeakers(events); sim != nil {
		speaker = sim
		reasons = append(reasons, SpeakerImpl)
		if *sim < 0.72 {
			reasons = append(reasons, "speaker_mismatch")
			voiceClone = math.Max(voiceClone, 0.40)
		} else {
			reasons = append(reasons, fmt.Sprintf("speaker_match_%.2f", *sim))
		}
	}
	if phoneResampled(events) {
		reasons = append(reasons, "phone_resampled")
	}

	combined := math.Max(maxDeepfakeProb, replayRisk*0.85)
	combined = math.Max(combined, voiceClone*0.9)

	confidence := 0.82
	if !mlCalled {
		confidence = 0.35
	}
	if len(events) == 0 || !hasMediaEvidence && !mlCalled {
		confidence = 0.20
		// Fail closed: no media evidence is not "likely real".
		combined = math.Max(combined, 0.55)
		reasons = append(reasons, "insufficient_signals")
	}

	status := classifyDeepfake(combined)
	implementation := "onnx"
	switch {
	case !mlCalled:
		implementation = "heuristic_fallback"
		reasons = append(reasons, "ml_unavailable_or_unscored")
	case containsReason(reasons, "heuristic_media_estimate") ||
		containsReason(reasons, "lip_sync_heuristic") ||
		containsReason(reasons, "voice_onnx_fallback") ||
		containsReason(reasons, "ml_deepfake_unavailable") ||
		containsReason(reasons, "ml_voice_unavailable") ||
		containsReason(reasons, "ml_liveness_unavailable") ||
		containsReason(reasons, "ml_unavailable_or_unscored"):
		implementation = "mixed"
	}
	return domain.DeepfakeResult{
		DeepfakeProbability: math.Round(combined*1000) / 1000,
		Confidence:          confidence,
		Status:              status,
		ReplayRisk:          math.Round(replayRisk*1000) / 1000,
		VoiceCloneRisk:      math.Round(voiceClone*1000) / 1000,
		TemporalRisk:        math.Round(temporal*1000) / 1000,
		LipSyncRisk:         math.Round(lip*1000) / 1000,
		AvSyncRisk:          math.Round(av*1000) / 1000,
		SpeakerMatch:        speaker,
		LivenessPassed:      livenessPassed,
		FaceMatch:           faceMatch,
		Implementation:      implementation,
		Reasons:             unique(reasons),
	}
}

func containsReason(xs []string, want string) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}

type livenessMotion struct {
	challenge string
	data      map[string]interface{}
}

func lastLivenessMotion(events []*domain.Event) *livenessMotion {
	var found *livenessMotion
	for _, ev := range events {
		if ev.Type != domain.EventTypeLivenessPassed && ev.Type != domain.EventTypeLivenessFailed && ev.Type != domain.EventTypeLivenessStarted {
			continue
		}
		ch, _ := eventdata.String(ev.Data["challenge"])
		motion, _ := ev.Data["motion"].(map[string]interface{})
		data := ev.Data
		if motion != nil {
			data = motion
			if ch != "" {
				data["challenge"] = ch
			}
		}
		found = &livenessMotion{challenge: ch, data: data}
	}
	return found
}

func frameScores(events []*domain.Event) []float64 {
	var scores []float64
	for _, ev := range events {
		if ev == nil || ev.Data == nil || ev.Type != domain.EventTypeFaceFrame {
			continue
		}
		scored, _ := ev.Data["server_scored"].(bool)
		if !scored {
			continue
		}
		if p, ok := eventdata.Float(ev.Data["deepfake_probability"]); ok {
			scores = append(scores, p)
		}
	}
	return scores
}

func temporalDelta(events []*domain.Event) *float64 {
	for i := len(events) - 1; i >= 0; i-- {
		ev := events[i]
		if ev == nil || ev.Data == nil {
			continue
		}
		feats := eventdata.Floats(ev.Data["ml_features"])
		if len(feats) > 26 {
			d := feats[26]
			return &d
		}
	}
	return nil
}

func heuristicEstimate(events []*domain.Event) float64 {
	prob := 0.35 // uncertain baseline when ML unavailable
	for _, ev := range events {
		switch ev.Type {
		case domain.EventTypeDeepfakeDetected:
			prob = math.Min(1.0, prob+0.5)
		case domain.EventTypeLivenessFailed:
			prob = math.Min(1.0, prob+0.35)
		case domain.EventTypeSuspiciousActivity:
			if _, ok := ev.Data["video_artifact"].(bool); ok {
				prob = math.Min(1.0, prob+0.2)
			}
		}
	}
	return prob
}

func classifyDeepfake(prob float64) string {
	switch {
	case prob < 0.2:
		return "likely_real"
	case prob < 0.6:
		return "suspicious"
	default:
		return "likely_deepfake"
	}
}

func unique(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

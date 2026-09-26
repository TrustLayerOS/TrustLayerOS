package deepfake

import (
	"math"

	"github.com/trustlayer/trustlayeros/internal/domain"
	"github.com/trustlayer/trustlayeros/internal/eventdata"
)

// SpeakerImpl names the embedding used when ECAPA is not on disk.
const SpeakerImpl = "spectral-speaker-v0"

// Resample linearly maps mono PCM from one sample rate onto another.
func Resample(pcm []float64, from, to int) []float64 {
	if from <= 0 || to <= 0 || from == to || len(pcm) == 0 {
		return pcm
	}
	n := int(math.Max(1, math.Round(float64(len(pcm))*float64(to)/float64(from))))
	out := make([]float64, n)
	if len(pcm) == 1 {
		for i := range out {
			out[i] = pcm[0]
		}
		return out
	}
	scale := float64(len(pcm)) / float64(n)
	last := len(pcm) - 1
	for i := range out {
		x := float64(i) * scale
		j := int(math.Floor(x))
		if j >= last {
			out[i] = pcm[last]
			continue
		}
		frac := x - float64(j)
		out[i] = pcm[j]*(1-frac) + pcm[j+1]*frac
	}
	return out
}

// SpectralEmbedding is 16 log-band energies at 16 kHz. Callers resample first.
// It is not a trained speaker network.
func SpectralEmbedding(pcm []float64) []float64 {
	freqs := [...]float64{80, 150, 250, 350, 500, 700, 1000, 1400, 1800, 2200, 2800, 3400, 4000, 5000, 6000, 7200}
	emb := make([]float64, len(freqs))
	if len(pcm) < 16 {
		return emb
	}
	if len(pcm) > 16000 {
		pcm = pcm[:16000]
	}
	n := len(pcm)
	var norm float64
	for b, hz := range freqs {
		w := 2 * math.Pi * hz / 16000
		var re, im float64
		for i := 0; i < n; i += 2 {
			re += pcm[i] * math.Cos(w*float64(i))
			im -= pcm[i] * math.Sin(w*float64(i))
		}
		e := math.Log1p(math.Hypot(re, im))
		emb[b] = e
		norm += e * e
	}
	if norm == 0 {
		return emb
	}
	norm = math.Sqrt(norm)
	for i := range emb {
		emb[i] /= norm
	}
	return emb
}

func cosine(a, b []float64) float64 {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	var dot float64
	for i := 0; i < n; i++ {
		dot += a[i] * b[i]
	}
	if dot < 0 {
		return 0
	}
	if dot > 1 {
		return 1
	}
	return dot
}

// AnnotateSpeaker stores a spectral embedding and drops nothing itself.
// Ingest removes audio_pcm afterwards. 8 kHz phone audio is resampled to 16 kHz.
func AnnotateSpeaker(ev *domain.Event) {
	if ev == nil || ev.Data == nil {
		return
	}
	switch ev.Type {
	case domain.EventTypeSpeakerReference, domain.EventTypeVoiceLiveness, domain.EventTypeVoiceCloneRisk, domain.EventTypeVoiceVerified:
	default:
		return
	}
	pcm, sr, ok := preparedPCM(ev.Data)
	if !ok {
		return
	}
	if sr == 8000 {
		ev.Data["phone_resampled"] = true
	}
	ev.Data["speaker_embedding"] = SpectralEmbedding(pcm)
	ev.Data["speaker_impl"] = SpeakerImpl
}

func preparedPCM(data map[string]interface{}) ([]float64, int, bool) {
	pcm := eventdata.Floats(data["audio_pcm"])
	if len(pcm) < 8 {
		return nil, 0, false
	}
	sr := 16000
	if n, ok := eventdata.Float(data["sample_rate"]); ok && n >= 8000 {
		sr = int(n)
	}
	if sr != 16000 {
		pcm = Resample(pcm, sr, 16000)
	}
	return pcm, sr, true
}

func embeddingFrom(ev *domain.Event) []float64 {
	if ev == nil || ev.Data == nil {
		return nil
	}
	if emb := eventdata.Floats(ev.Data["speaker_embedding"]); len(emb) >= 8 {
		return emb
	}
	pcm, _, ok := preparedPCM(ev.Data)
	if !ok {
		return nil
	}
	return SpectralEmbedding(pcm)
}

func matchSpeakers(events []*domain.Event) *float64 {
	var ref, probe []float64
	for _, ev := range events {
		if ev == nil {
			continue
		}
		emb := embeddingFrom(ev)
		if emb == nil {
			continue
		}
		switch ev.Type {
		case domain.EventTypeSpeakerReference:
			ref = emb
		case domain.EventTypeVoiceLiveness, domain.EventTypeVoiceCloneRisk, domain.EventTypeVoiceVerified:
			probe = emb
		}
	}
	if ref == nil || probe == nil {
		return nil
	}
	sim := math.Round(cosine(ref, probe)*1000) / 1000
	return &sim
}

func phoneResampled(events []*domain.Event) bool {
	for _, ev := range events {
		if ev == nil || ev.Data == nil {
			continue
		}
		if on, ok := ev.Data["phone_resampled"].(bool); ok && on {
			return true
		}
		n, ok := eventdata.Float(ev.Data["sample_rate"])
		if ok && int(n) == 8000 && len(eventdata.Floats(ev.Data["audio_pcm"])) >= 8 {
			return true
		}
	}
	return false
}

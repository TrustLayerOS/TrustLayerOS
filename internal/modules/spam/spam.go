package spam

import (
	"math"
	"strings"

	"github.com/trustlayer/trustlayeros/internal/domain"
)

// SpamResult holds the spam detection output.
type SpamResult struct {
	SpamProbability float64  `json:"spam_probability"`
	SpamScore       float64  `json:"spam_score"` // 0-100
	IsSpam          bool     `json:"is_spam"`
	Signals         []string `json:"signals"`
	Action          string   `json:"action"` // allow | limit | block
}

// Evaluate detects spam indicators from session events.
// It analyses content signals, behavioral frequency, and reputation.
func Evaluate(session *domain.Session, events []*domain.Event, reputation *domain.ReputationRecord) SpamResult {
	score := 5.0 // low baseline
	var signals []string

	messageCount := 0
	repeatedContent := 0
	automationSignals := 0
	lastContents := make([]string, 0, 10)

	for _, ev := range events {
		switch ev.Type {

		case domain.EventTypeCustom:
			// Look for message content signals
			if content, ok := ev.Data["message_content"].(string); ok {
				messageCount++
				// Check for near-duplicate content (simple substring check)
				for _, prev := range lastContents {
					if similarity(content, prev) > 0.80 {
						repeatedContent++
						score = math.Min(100, score+15)
						break
					}
				}
				lastContents = append(lastContents, content)
				if len(lastContents) > 10 {
					lastContents = lastContents[1:] // rolling window
				}

				// Check for spam keywords
				if containsSpamKeywords(content) {
					score = math.Min(100, score+20)
					signals = append(signals, "spam_keywords_detected")
				}

				// Detect AI-generated / templated content
				if isTemplated(content) {
					score = math.Min(100, score+15)
					signals = append(signals, "templated_content")
				}
			}

			// Message frequency signal
			if freq, ok := ev.Data["message_frequency"].(float64); ok && freq > 10 {
				score = math.Min(100, score+float64(freq)*2)
				signals = append(signals, "high_message_frequency")
			}

		case domain.EventTypeSuspiciousActivity:
			automationSignals++
			score = math.Min(100, score+12)
			signals = append(signals, "suspicious_activity")

		case domain.EventTypeAIAssistanceSignal:
			if prob, ok := ev.Data["probability"].(float64); ok && prob > 0.7 {
				score = math.Min(100, score+20)
				signals = append(signals, "ai_generated_content")
			}
		}
	}

	// High message volume in short session
	if messageCount > 20 {
		score = math.Min(100, score+float64(messageCount-20)*1.5)
		signals = append(signals, "high_volume_messages")
	}

	// Repeated content is a strong spam signal
	if repeatedContent >= 3 {
		score = math.Min(100, score+25)
		signals = append(signals, "repeated_content_pattern")
	}

	// Low reputation = higher spam probability
	if reputation != nil && reputation.Score < 30 {
		score = math.Min(100, score+20)
		signals = append(signals, "low_reputation")
	}

	prob := score / 100.0
	isSpam := score >= 60

	action := "allow"
	switch {
	case score >= 80:
		action = "block"
	case score >= 55:
		action = "limit"
	}

	return SpamResult{
		SpamProbability: math.Round(prob*1000) / 1000,
		SpamScore:       math.Round(score*10) / 10,
		IsSpam:          isSpam,
		Signals:         signals,
		Action:          action,
	}
}

// similarity is a fast Jaccard-like word overlap similarity between two strings.
func similarity(a, b string) float64 {
	if a == b {
		return 1.0
	}
	wordsA := strings.Fields(strings.ToLower(a))
	wordsB := strings.Fields(strings.ToLower(b))
	if len(wordsA) == 0 || len(wordsB) == 0 {
		return 0.0
	}

	setA := make(map[string]struct{}, len(wordsA))
	for _, w := range wordsA {
		setA[w] = struct{}{}
	}

	intersection := 0
	for _, w := range wordsB {
		if _, ok := setA[w]; ok {
			intersection++
		}
	}

	union := len(setA) + len(wordsB) - intersection
	if union == 0 {
		return 0.0
	}
	return float64(intersection) / float64(union)
}

// containsSpamKeywords checks for common spam indicators.
func containsSpamKeywords(content string) bool {
	lower := strings.ToLower(content)
	keywords := []string{
		"click here", "buy now", "free money", "you won",
		"limited offer", "act now", "crypto", "investment opportunity",
		"make money fast", "work from home", "congratulations you",
	}
	for _, kw := range keywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

// isTemplated detects suspiciously uniform / fill-in-the-blank content.
func isTemplated(content string) bool {
	// Simple heuristic: content with [brackets] or {braces} placeholders
	return strings.Contains(content, "[NAME]") ||
		strings.Contains(content, "{name}") ||
		strings.Contains(content, "{{") ||
		strings.Count(content, "http") > 3
}

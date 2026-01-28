package handoff

import (
	"strings"

	"github.com/servel-dev/hooty/internal/config"
)

// Detector determines when to hand off conversation to a human
type Detector struct {
	enabled          bool
	confidenceThresh float64
	triggerKeywords  []string
	maxAutoResponses int
}

func NewDetector(cfg config.HandoffConfig) *Detector {
	keywords := cfg.TriggerKeywords
	if len(keywords) == 0 {
		keywords = []string{
			"speak to human",
			"talk to agent",
			"real person",
			"human agent",
			"speak with someone",
			"customer service",
			"representative",
			"manager",
			"supervisor",
		}
	}
	maxResponses := cfg.MaxAutoResponses
	if maxResponses == 0 {
		maxResponses = 10
	}
	return &Detector{
		enabled:          cfg.Enabled,
		confidenceThresh: cfg.ConfidenceThresh,
		triggerKeywords:  keywords,
		maxAutoResponses: maxResponses,
	}
}

// ShouldHandoff determines if the conversation should be handed to a human
func (d *Detector) ShouldHandoff(message string, messageCount int) bool {
	if !d.enabled {
		return false
	}

	// Check for trigger keywords
	lowerMsg := strings.ToLower(message)
	for _, keyword := range d.triggerKeywords {
		if strings.Contains(lowerMsg, strings.ToLower(keyword)) {
			return true
		}
	}

	// Check if max auto responses exceeded
	if messageCount >= d.maxAutoResponses*2 { // *2 because we count both user and assistant messages
		return true
	}

	return false
}

// ShouldHandoffWithConfidence checks handoff with confidence score
// This can be extended to use LLM-based confidence scoring
func (d *Detector) ShouldHandoffWithConfidence(message string, messageCount int, confidence float64) bool {
	if !d.enabled {
		return false
	}

	// Low confidence responses should trigger handoff
	if confidence < d.confidenceThresh {
		return true
	}

	return d.ShouldHandoff(message, messageCount)
}

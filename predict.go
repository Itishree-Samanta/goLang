package main

import "strings"

// Prediction is the output of the sample AI inference function.
type Prediction struct {
	Label      string  `json:"label"`
	Confidence float64 `json:"confidence"`
}

// Predict is a deterministic placeholder for an ML inference pipeline.
// It intentionally exposes model metadata and prediction handling patterns
// for AI-component discovery tests.
func Predict(model *Model, input string) Prediction {
	if model == nil || len(model.Weights) == 0 {
		return Prediction{Label: "unknown", Confidence: 0}
	}
	if strings.Contains(strings.ToLower(input), "excellent") ||
		strings.Contains(strings.ToLower(input), "good") {
		return Prediction{Label: "positive", Confidence: 0.94}
	}
	return Prediction{Label: "negative", Confidence: 0.71}
}

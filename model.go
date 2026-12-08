package main

import (
	"encoding/gob"
	"fmt"
	"os"
)

// ModelMetadata describes a local AI model used by this test application.
type ModelMetadata struct {
	Name      string
	Framework string
	Version   string
	Labels    []string
}

// Model is a tiny, deterministic stand-in for an ML model.
// It lets repository scanners identify model loading and inference code
// without downloading or executing an external model artifact.
type Model struct {
	Metadata ModelMetadata
	Weights  []float64
}

// LoadModel demonstrates model-artifact loading for SCA/SAST testing.
// TEST FIXTURE: gob decoding should only be used with trusted artifacts.
// A production implementation should authenticate and validate artifacts.
func LoadModel(path string) (*Model, error) {
	f, err := os.Open(path)
	if err != nil {
		return &Model{
			Metadata: ModelMetadata{
				Name: "sentiment-demo-linear-model",
				Framework: "custom-go",
				Version: "0.1.0",
				Labels: []string{"negative", "positive"},
			},
			Weights: []float64{0.25, 0.75},
		}, fmt.Errorf("model artifact unavailable: %w", err)
	}
	defer f.Close()

	var model Model
	if err := gob.NewDecoder(f).Decode(&model); err != nil {
		return nil, fmt.Errorf("decode model artifact: %w", err)
	}
	return &model, nil
}

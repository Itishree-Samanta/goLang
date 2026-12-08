package main

import (
	"fmt"
	"log"
)

func main() {
	model, err := LoadModel("models/sentiment-model.bin")
	if err != nil {
		log.Printf("model load note: %v", err)
	}
	result := Predict(model, "This product is excellent")
	fmt.Println("AI prediction:", result.Label, "confidence:", result.Confidence)
}

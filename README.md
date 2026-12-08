# QShield Go AI/ML Security Test Repository

This is a small **test-only** Go repository intended to check whether QShield:
- recognizes Go source files and the Go language;
- identifies AI/ML model metadata, model loading, and prediction logic;
- detects selected insecure coding patterns in Go source.

## Files
- `main.go` — sample application entry point.
- `model.go` — model metadata and local model-artifact loading.
- `predict.go` — deterministic sample inference/prediction logic.
- `security_test_fixtures.go` — intentionally insecure patterns for scanner testing.
- `ai_model_inventory.json` — AI model inventory and expected test findings.
- `go.mod` — Go module declaration.

## Run locally
Requires Go 1.22 or later.

```bash
go test ./...
go run .
```

The sample app does not require a real model file. If the model artifact is absent, it uses a small in-memory demonstration model.

## Important safety note
The insecure patterns in `security_test_fixtures.go` are deliberately included as **static-analysis test fixtures**. The credential is fake. Do not use this repository as production code, do not deploy it, and do not put real credentials or sensitive data in it.

## Suggested QShield test
1. Push the complete repository to a GitHub repository.
2. Ensure the default branch contains all files, including the `.go` files and `go.mod`.
3. Configure a QShield repository scan against that branch.
4. Check whether Go is identified and whether the AI model inventory and security findings are detected.
5. Compare the scanner output with the test patterns listed in `ai_model_inventory.json`.

Note: QShield detection depends on the enabled analyzers and supported rules. The inventory lists expected patterns; it does not guarantee every rule will be reported.

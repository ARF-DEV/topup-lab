.PHONY: run-dev

run-dev:
	CGO_ENABLED=0 go run ./cmd/http

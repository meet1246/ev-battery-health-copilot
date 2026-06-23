.PHONY: run test tidy build

# Run the API server on http://localhost:8080.
run:
	go run ./cmd/server

# Run all backend tests.
test:
	go test ./...

# Tidy and download module dependencies.
tidy:
	go mod tidy

# Build the server binary into ./bin.
build:
	go build -o bin/server ./cmd/server

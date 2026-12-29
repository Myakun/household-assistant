.PHONY: build lint run test tidy

build:
	go build -o bin/api ./cmd/api

lint:
	golangci-lint run

# Run the API, loading variables from .env into the environment.
run:
	set -a && . ./../../.env && set +a && go run ./cmd/api

test:
	go test ./...

tidy:
	go mod tidy

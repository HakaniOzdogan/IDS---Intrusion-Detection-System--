.PHONY: build test lint run vet tidy

build:
	go build ./...

vet:
	go vet ./...

lint:
	golangci-lint run

test:
	go test ./... -v

run:
	go run ./cmd/idsd

tidy:
	go mod tidy

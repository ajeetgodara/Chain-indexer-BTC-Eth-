.PHONY: build run-indexer run-api test

build:
	go build -o bin/indexer cmd/indexer/main.go
	go build -o bin/api cmd/api/main.go

run-indexer:
	go run cmd/indexer/main.go

run-api:
	go run cmd/api/main.go

test:
	go test ./...

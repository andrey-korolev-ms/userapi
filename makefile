.PHONY: run build test

run:
	go run ./cmd/api/main.go

build: 
	go build -o userapi ./cmd/api

test:
	go test ./... -race -cover

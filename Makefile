.PHONY: run test lint

run:
	go run cmd/api/main.go

test:
	go test ./...

lint:
	golangci-lint run
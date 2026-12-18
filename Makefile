.PHONY: fmt vet test test-race build run
fmt:
	gofmt -w ./cmd ./internal
vet:
	go vet ./...
test:
	go test ./...
test-race:
	go test -race ./...
build:
	go build -o bin/northstar-api ./cmd/api
run:
	go run ./cmd/api

.PHONY: run test test-verbose build fmt vet check

run:
	go run ./cmd/ingestion

test:
	go test ./...

test-verbose:
	go test ./... -v

build:
	go buil ./... -v

fmt:
	gofmt -w .

vet:
	go vet ./...

check: fmt vet test
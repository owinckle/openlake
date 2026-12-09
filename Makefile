.PHONY: run test test-verbose build fmt vet check

run:
	go run ./cmd/ingestion

test:
	go test ./...

test-verbose:
	go test ./... -v

build:
	go build ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

db-start:
	sudo service postgresql start

db-status:
	sudo service postgresql status

db-stop:
	sudo service postgresql stop

check: fmt vet test
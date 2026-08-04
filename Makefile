.PHONY: build fmt install test test-race vet

build:
	go build -o bin/terraform-provider-xata .

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')
	terraform fmt -recursive

install: build

test:
	go test ./...

test-race:
	go test -race ./...

vet:
	go vet ./...

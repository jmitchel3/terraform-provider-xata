.PHONY: build fmt install test test-acceptance test-race vet

build:
	go build -o bin/terraform-provider-xata .

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')
	terraform fmt -recursive

install: build

test:
	go test ./...

test-acceptance:
	TF_ACC=1 go test -v -timeout 40m ./internal/provider -run '^TestAcc'

test-race:
	go test -race ./...

vet:
	go vet ./...

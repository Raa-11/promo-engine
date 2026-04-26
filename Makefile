CONFIG ?= config.yml

.PHONY: run build test tidy

run:
	go run . -c $(CONFIG)

build:
	go build -o bin/promo-engine .

test:
	go test ./...

tidy:
	go mod tidy

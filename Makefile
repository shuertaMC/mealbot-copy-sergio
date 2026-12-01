.PHONY: install build run test race vet lint vuln check

install:
	go mod download

build:
	go build -o mealbot .

run: build
	./mealbot

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

lint:
	golangci-lint run ./...

vuln:
	govulncheck ./...

check: vet lint race vuln

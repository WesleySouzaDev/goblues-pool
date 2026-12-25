.PHONY: run build docs test clear

run: build
	./bin/server

build: docs
	CGO_ENABLED=0 go build -o bin/server .

docs:
	swag init -g main.go -o docs

test:
	go test ./...

clear:
	rm -rf bin/

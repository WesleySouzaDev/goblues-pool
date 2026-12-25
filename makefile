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

.PHONY: docker-build docker-test docker-up docker-down

docker-build:
	docker build -t goblues-pool:latest .

docker-test:
	docker build --target test .

docker-up:
	docker compose up -d --build --wait

docker-down:
	docker compose down

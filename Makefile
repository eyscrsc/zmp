APP_NAME = zmp-api

.PHONY: run tidy test build docker-build

run:
	go run ./cmd/api

tidy:
	go mod tidy

test:
	go test ./...

build:
	mkdir -p bin
	go build -o bin/$(APP_NAME) ./cmd/api

docker-build:
	docker build -t eyscrsc/$(APP_NAME):local .


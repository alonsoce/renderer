APP=renderer

.PHONY: deps run build test tidy docker-build

deps:
	go mod download

run:
	go run ./cmd/api

build:
	go build -o bin/$(APP) ./cmd/api

test:
	go test ./...

tidy:
	go mod tidy

docker-build:
	docker build -t $(APP):latest .

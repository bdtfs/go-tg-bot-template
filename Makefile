BIN := "./bin/bot"
DOCKER_IMG := "go-tg-bot:develop"

RELEASE := "develop"
GIT_HASH := $(shell git log --format="%h" -n 1 2>/dev/null || echo "unknown")
LDFLAGS := -X main.appVersion=$(RELEASE) -X main.gitHash=$(GIT_HASH)

.PHONY: deps build run test lint docker-build docker-run

deps:
	go mod tidy

build: deps
	go build -v -o $(BIN) -ldflags "$(LDFLAGS)" ./cmd/bot

run: build
	./bin/bot

test:
	go clean --testcache && go test -count 1 -race ./...

lint:
	golangci-lint run ./...

docker-build:
	docker build -t $(DOCKER_IMG) .

docker-run:
	docker run --rm --env-file .env $(DOCKER_IMG)

BIN := "./bin/bot"
DOCKER_IMG := "go-tg-bot:develop"

RELEASE := "develop"
GIT_HASH := $(shell git log --format="%h" -n 1 2>/dev/null || echo "unknown")
LDFLAGS := -X main.appVersion=$(RELEASE) -X main.gitHash=$(GIT_HASH)

.PHONY: deps build run test int-test arch-test lint vet verify docker-build docker-run

deps:
	go mod tidy

build: deps
	go build -v -o $(BIN) -ldflags "$(LDFLAGS)" ./cmd/bot

run: build
	./bin/bot

test:
	go clean --testcache && go test -count 1 -race ./...

int-test:
	go test -tags=integration -count 1 -race ./...

arch-test:
	go test -count 1 -race ./internal/architecture

lint:
	golangci-lint run ./...

vet:
	go vet ./...

verify: lint test int-test arch-test vet
	go build ./...

docker-build:
	docker build -t $(DOCKER_IMG) .

docker-run:
	docker run --rm --env-file .env $(DOCKER_IMG)

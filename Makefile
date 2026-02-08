GOOS := $(shell go env GOOS)
GOARCH := $(shell go env GOARCH)

TAG_NAME := $(shell git describe --abbrev=0 --exact-match 2> /dev/null || echo "main")
COMMIT_HASH := $(shell git rev-parse HEAD)
BUILD_TIMESTAMP := $(shell date '+%Y-%m-%dT%H:%M:%S')

BIN_NAME := tsfauth-$(GOOS)-$(GOARCH)

TAILSCALE_IP := $(shell tailscale ip --1)

.DEFAULT_GOAL := build

.PHONY: dev build clean

clean:
	rm -f $(BIN_NAME)
	rm -rf data/

dev:
	TAG_NAME=$(TAG_NAME) COMMIT_HASH=$(COMMIT_HASH) BUILD_TIMESTAMP=$(BUILD_TIMESTAMP) TAILSCALE_IP=$(TAILSCALE_IP) docker compose -f docker-compose.dev.yml up --build --force-recreate --remove-orphans

build:
	CGO_ENABLED=0 go build -ldflags "-s -w \
    -X main.TagName=$(TAG_NAME) \
    -X main.CommitHash=$(COMMIT_HASH) \
    -X main.BuildTimestamp=$(BUILD_TIMESTAMP)" -o ${BIN_NAME} tsfauth.go

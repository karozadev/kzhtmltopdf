BINARY     := htmlpdf
VERSION    := 1.0.0
BUILD_DIR  := dist
GO_FLAGS   := -ldflags="-s -w -X main.version=$(VERSION)"

.PHONY: all build install clean test lint

all: build

## build: compile pour l'OS courant
build:
	@mkdir -p $(BUILD_DIR)
	go build $(GO_FLAGS) -o $(BUILD_DIR)/$(BINARY) .
	@echo "✓ Binaire : $(BUILD_DIR)/$(BINARY)"

## install: installe dans $GOPATH/bin
install:
	go install $(GO_FLAGS) .
	@echo "✓ Installé : $(shell go env GOPATH)/bin/$(BINARY)"

## build-all: cross-compilation Linux / macOS / Windows
build-all:
	@mkdir -p $(BUILD_DIR)
	GOOS=linux   GOARCH=amd64 go build $(GO_FLAGS) -o $(BUILD_DIR)/$(BINARY)-linux-amd64 .
	GOOS=darwin  GOARCH=amd64 go build $(GO_FLAGS) -o $(BUILD_DIR)/$(BINARY)-darwin-amd64 .
	GOOS=darwin  GOARCH=arm64 go build $(GO_FLAGS) -o $(BUILD_DIR)/$(BINARY)-darwin-arm64 .
	GOOS=windows GOARCH=amd64 go build $(GO_FLAGS) -o $(BUILD_DIR)/$(BINARY)-windows-amd64.exe .
	@echo "✓ Binaires cross-plateforme dans $(BUILD_DIR)/"

## test: lance les tests
test:
	go test ./... -v

## lint: vérifie le code avec golangci-lint
lint:
	golangci-lint run ./...

## clean: supprime les artefacts de build
clean:
	rm -rf $(BUILD_DIR)
	@echo "✓ Nettoyé"

## deps: installe les dépendances
deps:
	go mod download
	go mod tidy

help:
	@grep -E '^##' $(MAKEFILE_LIST) | sed 's/## //'
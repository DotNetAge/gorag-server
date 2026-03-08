.PHONY: build test run clean docker docker-up docker-down help

BINARY_NAME=gorag-server
CLI_NAME=gorag
VERSION=$(shell git describe --tags --always)
BUILD_TIME=$(shell date -u '+%Y-%m-%d %H:%M:%S')
GIT_COMMIT=$(shell git rev-parse --short HEAD)

all: build

build:
	@echo "Building $(BINARY_NAME)..."
	go build -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.GitCommit=$(GIT_COMMIT)" \
		-o $(BINARY_NAME) ./cmd/server

build-cli:
	@echo "Building CLI..."
	go build -o $(CLI_NAME) ./cmd/cli

test:
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

run: build
	./$(BINARY_NAME) serve --config configs/default.yaml

fmt:
	go fmt ./...
	gofmt -w -s .

lint:
	golangci-lint run

proto:
	protoc --go_out=. --go-grpc_out=. proto/*.proto

docker:
	docker build -t $(BINARY_NAME):$(VERSION) .
	docker tag $(BINARY_NAME):$(VERSION) $(BINARY_NAME):latest

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f $(BINARY_NAME)

clean:
	rm -f $(BINARY_NAME) $(CLI_NAME) coverage.out coverage.html
	go clean -cache

distclean: clean
	rm -rf bin dist

deps:
	go mod download
	go mod tidy

help:
	@echo "GoRAG Server Makefile"
	@echo ""
	@echo "Usage:"
	@echo "  make build        - Build server binary"
	@echo "  make build-cli    - Build CLI tool"
	@echo "  make test         - Run tests"
	@echo "  make run          - Run server"
	@echo "  make fmt          - Format code"
	@echo "  make lint         - Lint code"
	@echo "  make proto        - Generate protobuf"
	@echo "  make docker       - Build Docker image"
	@echo "  make docker-up    - Start docker-compose"
	@echo "  make docker-down  - Stop docker-compose"
	@echo "  make clean        - Clean build files"

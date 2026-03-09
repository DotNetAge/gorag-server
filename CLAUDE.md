# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

GoRAG Server is a RAG (Retrieval-Augmented Generation) microservice built on the [gorag](https://github.com/DotNetAge/gorag) framework. It exposes a unified RAG engine via CLI, HTTP REST API (Gin), and gRPC interfaces.

**Important:** The `gorag` library is a local dependency via `replace` directive in go.mod pointing to `../gorag`. Changes to the gorag library APIs directly affect this project.

## Build & Development Commands

```bash
make build          # Build server binary → ./gorag-server
make build-cli      # Build CLI binary → ./gorag
make test           # Run tests with race detector + coverage report
make run            # Build and run server with configs/default.yaml
make fmt            # Format code (go fmt + gofmt -s)
make lint           # Run golangci-lint
make proto          # Regenerate protobuf (protoc --go_out --go-grpc_out)
make deps           # go mod download + tidy
make docker-up      # Start Qdrant + GoRAG via docker-compose
```

Run a single test: `go test -v -run TestName ./internal/service/...`

## Architecture

```
cmd/server/main.go    → HTTP + gRPC server entry point
cmd/cli/              → Cobra CLI (serve, index, query, chat, plugin, version)
  root.go             → Initializes config + service.Manager on startup
internal/
  config/config.go    → YAML config via Viper, env vars prefixed GORAG_
  service/
    service.go        → Core Service: wraps rag.Engine, builds embedder/LLM/vectorstore from config
    manager.go        → Manager: owns Service + HTTP/gRPC server lifecycle
    http_handler.go   → Gin routes under /api/v1 (health, index, query, chat) + middleware
    grpc_handler.go   → gRPC GoRAGService implementation
proto/                → Protobuf definitions + generated Go code
configs/default.yaml  → Default configuration (comments in Chinese)
```

**Key flow:** `config.Load()` → `service.New()` (builds gorag Engine with embedder, LLM, vectorstore, reranker, HyDE, etc.) → `service.NewManager()` (wraps Service, starts HTTP + gRPC servers)

**CLI commands** access the RAG engine through `manager.GetService()` which returns the `*Service`.

## Configuration

- YAML config loaded from `configs/default.yaml`
- Environment variables override config with `GORAG_` prefix (e.g., `GORAG_SERVER_HTTP_PORT`)
- API keys use `${ENV_VAR}` syntax in YAML and are expanded via `os.ExpandEnv`
- Supported providers: embedding (openai, ollama), LLM (openai, anthropic, ollama), vectorstore (qdrant, memory)
- Default ports: HTTP 8080, gRPC 50051

## Key Dependencies

- `github.com/DotNetAge/gorag` — core RAG engine (local replace)
- `github.com/gin-gonic/gin` — HTTP framework
- `github.com/spf13/cobra` + `viper` — CLI + config
- `google.golang.org/grpc` + `protobuf` — gRPC
- `go.uber.org/zap` — structured logging
- `golang.org/x/time/rate` — rate limiting

## Current State / Known Issues

The project is under active development. Several gorag API calls in `service.go` don't match the current gorag library signatures (e.g., `retrieval.NewMultiHopRAG`, `retrieval.NewRAGFusion`, `embeddingOpenAI.Config.Dimension`). CLI commands `query` and `plugin` reference `manager.GetEngine()` which doesn't exist — should use `manager.GetService()`. The `http_handler.go` streaming endpoint has a type mismatch (`http.ResponseWriter` vs `io.Writer`). Always check the gorag library's actual API signatures before modifying service.go.

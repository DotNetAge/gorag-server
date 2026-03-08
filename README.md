# GoRAG Server - Production-Ready RAG Microservice

[![Go Report Card](https://goreportcard.com/badge/github.com/DotNetAge/gorag-server)](https://goreportcard.com/report/github.com/DotNetAge/gorag-server)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Docker Pulls](https://img.shields.io/docker/pulls/dotnetage/gorag-server)](https://hub.docker.com/r/dotnetage/gorag-server)

**GoRAG Server** - Production-ready RAG microservice with automatic file monitoring, plugin hot-reload, and multi-vector database support

## 🚀 Features

### Core Capabilities
- 📡 **RESTful API + gRPC + CLI** - Three interface types for all scenarios
- 🔄 **Automatic File Monitoring** - Real-time indexing when files change
- 🔌 **Plugin Hot-Reload** - Dynamic parser loading without restart
- 💾 **Multi-Vector Database** - Qdrant (default), Milvus, Weaviate, Pinecone, Memory
- ⚡ **High Performance** - Optimized for production workloads
- 🎯 **Production Ready** - CORS, rate limiting, monitoring, graceful shutdown

### RESTful API Endpoints
```bash
POST   /api/v1/index/file          # Index single file
POST   /api/v1/index/directory     # Index directory
POST   /api/v1/query               # Query
POST   /api/v1/chat                # Chat query
GET    /api/v1/health              # Health check
GET    /api/v1/stats               # Statistics
GET    /api/v1/collections         # List collections
DELETE /api/v1/collection/:name    # Delete collection
```

### CLI Commands
```bash
gorag serve                    # Start server
gorag index <path>             # Index file/directory
gorag query "<query>"          # Query
gorag chat                     # Interactive chat
gorag plugin list              # List plugins
gorag plugin install <url>     # Install plugin
gorag plugin reload            # Reload plugins
```

## 📦 Installation

### Quick Start (Docker Compose)

```bash
# Clone repository
git clone https://github.com/DotNetAge/gorag-server.git
cd gorag-server

# Start all services (one command!)
docker-compose up -d

# Check status
docker-compose ps

# View logs
docker-compose logs -f gorag-server
```

### Local Installation

```bash
# Build from source
make build

# Run tests
make test

# Start server
make run

# Or use binary directly
./gorag-server serve --config configs/default.yaml
```

### Docker

```bash
# Pull image
docker pull dotnetage/gorag-server:latest

# Run container
docker run -d \
  -p 8080:8080 \
  -p 50051:50051 \
  -v $(pwd)/data:/data \
  -v $(pwd)/plugins:/plugins \
  -e OPENAI_API_KEY=your_key \
  dotnetage/gorag-server:latest
```

## ⚙️ Configuration

### Basic Configuration

```yaml
# config.yaml

server:
  http:
    port: 8080
  grpc:
    port: 50051

vectorstore:
  type: qdrant  # qdrant, milvus, weaviate, pinecone, memory
  qdrant:
    host: localhost
    port: 6333
    collection: gorag-main

embedding:
  provider: openai
  model: text-embedding-3-small
  api_key: ${OPENAI_API_KEY}

llm:
  provider: openai
  model: gpt-4o-mini
  api_key: ${OPENAI_API_KEY}
```

### Automatic Indexing Configuration

```yaml
indexing:
  watch_dirs:
    - path: /data/docs
      recursive: true
      patterns: ["*.md", "*.txt"]
      exclude: ["node_modules", ".git"]
  
  debounce_interval: 2s
  batch_size: 10
  concurrency: 4
```

### Parser Configuration

```yaml
parsers:
  enabled:
    - markdown
    - text
    - pdf
    - json
    - yaml
  
  plugin_dir: ./plugins
```

## 🎯 Usage Examples

### RESTful API

```bash
# Health check
curl http://localhost:8080/api/v1/health

# Index file
curl -X POST http://localhost:8080/api/v1/index/file \
  -H "Content-Type: application/json" \
  -d '{"path": "/data/docs/readme.md"}'

# Query
curl -X POST http://localhost:8080/api/v1/query \
  -H "Content-Type: application/json" \
  -d '{"query": "What is RAG?", "top_k": 5}'

# Chat
curl -X POST http://localhost:8080/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{"query": "Explain RAG in simple terms"}'
```

### CLI

```bash
# Start server
gorag serve --port 8080

# Index documents
gorag index ./docs --recursive

# Query
gorag query "What is retrieval-augmented generation?"

# Interactive chat
gorag chat

# Plugin management
gorag plugin list
gorag plugin install github.com/DotNetAge/gorag-audio
gorag plugin reload
```

### gRPC (Go Client)

```go
import (
    pb "github.com/DotNetAge/gorag-server/proto"
)

conn, _ := grpc.Dial("localhost:50051", grpc.WithInsecure())
client := pb.NewGoRAGServiceClient(conn)

resp, _ := client.Query(ctx, &pb.QueryRequest{
    Query: "What is RAG?",
    TopK:  5,
})
```

## 🏗️ Architecture

```
gorag-server/
├── cmd/
│   ├── server/           # HTTP + gRPC server
│   └── cli/              # CLI tool
├── internal/
│   ├── api/rest/         # RESTful handlers
│   ├── api/grpc/         # gRPC service
│   ├── service/          # Business logic
│   ├── config/           # Configuration
│   └── watcher/          # File system watcher
├── proto/                # Protobuf definitions
├── configs/              # Configuration files
└── plugins/              # Plugin directory
```

## 🔧 Development

### Build Commands

```bash
make build          # Build server
make build-cli      # Build CLI tool
make test           # Run tests
make fmt            # Format code
make lint           # Lint code
make proto          # Generate protobuf
make docker         # Build Docker image
make docker-up      # Start docker-compose
make clean          # Clean build artifacts
```

### Running Tests

```bash
# All tests
make test

# With coverage
go test -v -cover ./...

# Specific package
go test ./internal/api/rest/...
```

## 📊 Monitoring

### Prometheus Metrics

```bash
# Access metrics endpoint
curl http://localhost:9090/metrics

# Available metrics:
# - gorag_index_documents_total
# - gorag_query_requests_total
# - gorag_query_latency_seconds
# - gorag_vectorstore_size
```

### Grafana Dashboard

Import dashboard ID `XXXXX` for pre-built GoRAG monitoring panel.

## 🚀 Deployment

### Kubernetes

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gorag-server
spec:
  replicas: 3
  template:
    spec:
      containers:
      - name: gorag-server
        image: dotnetage/gorag-server:latest
        ports:
        - containerPort: 8080
        - containerPort: 50051
        env:
        - name: OPENAI_API_KEY
          valueFrom:
            secretKeyRef:
              name: openai-secret
              key: api-key
```

### Environment Variables

```bash
export OPENAI_API_KEY=sk-...
export QDRANT_API_KEY=...
export GORAG_CONFIG=/path/to/config.yaml
```

## 📝 Documentation

- [API Documentation](docs/openapi.yaml)
- [Deployment Guide](docs/deployment.md)
- [Configuration Reference](configs/default.yaml)
- [Plugin Development Guide](docs/plugin-development.md)

## 🤝 Contributing

Contributions are welcome! Please read our [Contributing Guidelines](CONTRIBUTING.md) first.

## 📄 License

MIT License - see [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Built on [GoRAG](https://github.com/DotNetAge/gorag) framework
- Uses [Gin](https://github.com/gin-gonic/gin) for HTTP server
- Uses [gRPC](https://grpc.io/) for RPC
- Uses [Cobra](https://github.com/spf13/cobra) for CLI
- Uses [Viper](https://github.com/spf13/viper) for configuration

## 📞 Support

- GitHub Issues: [Report issues](https://github.com/DotNetAge/gorag-server/issues)
- Discord: [Join community](https://discord.gg/xxxxx)
- Email: support@gorag.ai

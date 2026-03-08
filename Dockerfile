FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git make ca-certificates

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
ARG BUILD_TIME
ARG GIT_COMMIT

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags "-s -w -X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME} -X main.GitCommit=${GIT_COMMIT}" \
    -o gorag-server ./cmd/server

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags "-s -w" \
    -o gorag ./cmd/cli

FROM debian:bullseye-slim

RUN apt-get update && apt-get install -y ca-certificates curl && rm -rf /var/lib/apt/lists/*

RUN groupadd -r gorag && useradd -r -g gorag gorag

COPY --from=builder /build/gorag-server /usr/bin/gorag-server
COPY --from=builder /build/gorag /usr/bin/gorag
COPY configs/default.yaml /etc/gorag/config.yaml

RUN mkdir -p /data /plugins /var/log/gorag && chown -R gorag:gorag /data /plugins /var/log/gorag

USER gorag

EXPOSE 8080 50051 9090

HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/api/v1/health || exit 1

WORKDIR /data

ENTRYPOINT ["gorag-server"]
CMD ["serve", "--config", "/etc/gorag/config.yaml"]

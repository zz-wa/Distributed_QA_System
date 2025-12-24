# GoProbe Platform

GoProbe is a distributed high-concurrency load testing platform.
It features a Master-Worker architecture, REST API for job management, and SQLite persistence.

## Architecture

- **Master Node**: 
  - Exposes REST API (`/api/v1/task`)
  - Dispatches tasks to workers
  - Persists data to SQLite (`goprobe.db`)
- **Worker Node**:
  - Registers with Master
  - Executes load tests (goroutines)
  - Reports metrics (RPS, P99) back to Master

## Prerequisites

- Go 1.20+
- GCC (for SQLite CGO)

## Installation

```bash
# Install dependencies
go mod tidy
```

## Usage

### 1. Start Master
```bash
go run cmd/master/main.go -p 8080
```

### 2. Start Worker(s)
```bash
go run cmd/worker/main.go -p 9090 -master http://localhost:8080
```

### 3. Submit Task
```bash
curl -X POST http://localhost:8080/api/v1/task \
  -H "Authorization: Bearer secret-goprobe-token" \
  -H "Content-Type: application/json" \
  -d '{
    "url": "http://example.com",
    "method": "GET",
    "concurrency": 10,
    "duration": "10s"
  }'
```

### 4. Check Results
Results are printed to Master console and saved to `goprobe.db`.

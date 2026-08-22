# urlshort

A simple URL shortener built in Go with an HTTP API and CLI client.

## Features

- Shorten long URLs into short codes
- Redirect short codes to original URLs
- List all stored URLs
- Delete short URLs
- SQLite storage (no external database needed)

## Project Structure

```
├── cmd/
│   ├── api/        # HTTP server
│   └── cli/        # Command-line client
├── internal/
│   ├── db/         # SQLite storage layer
│   └── handler/    # HTTP request handlers
└── go.mod
```

## Getting Started

### Prerequisites

- Go 1.22+
- GCC (required for SQLite via cgo)

### Install

```bash
git clone https://github.com/your-username/urlshort.git
cd urlshort
go mod tidy
```

### Run the API server

```bash
go run ./cmd/api
```

The server starts on port 8080 by default. Set `PORT` env var to change it.

### Use the CLI

```bash
# Shorten a URL
go run ./cmd/cli shorten https://example.com

# List all URLs
go run ./cmd/cli list

# Delete a short URL
go run ./cmd/cli delete <code>
```

Set `URLSHORT_BASE` to point the CLI at a different server (default: `http://localhost:8080`).

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/shorten` | Create a short URL |
| GET | `/api/urls` | List all URLs |
| DELETE | `/api/urls/{code}` | Delete a URL |
| GET | `/{code}` | Redirect to original URL |

### Example

```bash
# Create
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://boot.dev"}'

# Response
# {"code":"a1b2c3","url":"https://boot.dev","created_at":"2024-01-01T00:00:00Z"}
```

## Built With

- Go standard library (`net/http`)
- [mattn/go-sqlite3](https://github.com/mattn/go-sqlite3)

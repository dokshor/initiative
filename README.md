# ID Watchdog — Dashboard API

A Golang **Backend for Frontend (BFF)** service built with **hexagonal architecture** (ports & adapters). It aggregates user profile and todo data from [dummyjson.com](https://dummyjson.com) into a single dashboard endpoint.

## Architecture

The project follows a strict hexagonal layout.
**Dependency rule**: adapters depend on ports; the core never imports adapter packages.

## Features

- **Concurrent fetching** — User and Todos are retrieved in parallel via goroutines
- **2-second timeout** — Strict HTTP client deadline for external API resilience
- **Partial failure handling** — If todos are unavailable, user data is still returned with a `"Todos Unavailable"` warning
- **Zero external dependencies** — Built with the Go standard library only

## Prerequisites

- [Go 1.21+](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/) (optional)

## Quick Start

### Run locally

```bash
go run ./cmd/api
```

### Run with Docker

```bash
docker compose up --build
```

The server starts on `http://localhost:8080`.

### Query the dashboard

```bash
curl -s http://localhost:8080/dashboard/1 | jq .
```

Valid user IDs: **1 – 8**

### Example response

```json
{
  "id": 1,
  "full_name": "Emily Johnson",
  "status": "Rookie",
  "pending_task_count": 1,
  "next_urgent_task": "Learn Javascript",
  "error_warning": null
}

```

### Run tests

```bash
go test -v ./...
```

## Design Decisions

| Decision | Rationale |
|---|---|
| Hexagonal architecture | Clean separation between domain logic and infrastructure |
| Domain methods (`FullName()`, `Status()`) | Business rules live on the entities, not scattered across services |
| Private DTOs in adapters | Anti-corruption layer — the external JSON shape never leaks into the core |
| `sync.WaitGroup` for concurrency | Lightweight, both fetches are independent with no shared state |
| Interface-based ports | Enables unit-testing the service with stub repositories |
| Compile-time interface checks | `var _ port.X = (*Impl)(nil)` catches wiring errors at build time |
| `*string` for nullable JSON in handler only | Domain uses plain types; serialization concern stays in the adapter |

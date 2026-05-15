# demo-notice-service

A Go microservice demonstrating layered architecture (handler -> service -> repository).


---

## Tech Stack

| Component | Technology |
|---|---|
| Language | Go 1.25 |
| HTTP Framework | Echo v5 |
| Database | MySQL via GORM |
| CLI | Cobra |
| Storage | Google Cloud Storage |

---

## Architecture Overview

The service follows a layered architecture:


## Directory Structure

```text

├── adapters/                          # External adapters (ports & adapters pattern)
│   ├── primary/                       # Incoming interfaces (HTTP handlers)
│   │   └── http/
│   │       └── handler.go             # HTTP request handlers for OAuth operations
│   │       └── routes.go              # HTTP routing
│   │       └── middleware.go          # API middleware
│   └── secondary/                     # Outgoing interfaces (external dependencies)
│       ├── gcs/
│       │   └── notice_repository.go   # Kratos identity service adapter
├── core/                              # Business logic (domain-driven design)
│   ├── domains/                        # Domain entities
│   │   ├── notice.go
│   ├── ports/                         # Application interfaces (contracts)
│   │   ├── notice.go                  # Notice repository interface
│   ├── services/                       # Business use cases orchestrating domain logic
│   │   ├── notice.go                  # Notice service usecases
├── cmd/                               # CLI commands
│   ├── root.go                        # Root command
│   ├── serve/
│   │   └── root.go                    # Serve command (runs server)
├── config/                            # Configuration management
│   └── config.go                      # Environment configuration loader
|-- internal
│   ├── gcs.go
│   ├── dependency.go
├── docker/                            # Docker configurations
├── migrations/                        # Database migrations
├── main.go                            # Application entry point
├── go.mod                             # Go module dependencies
├── docker-compose.yaml                # Docker Compose configuration

```


### `main.go`
Entry point. Delegates execution to the `cmd` package via `cmd.Execute()`.

---

### `adapters/`
Hexagonal adapters layer: inbound interfaces and outbound integrations.
  
### `adapters/primary/`
Entry points into the app (HTTP handlers and PubSub consumers).
  - `api` - Echo API handlers, routes, middleware, and transport models.

### `adapters/secondary/`
Entry points into the app (HTTP handlers and PubSub consumers).
  
  - `gcs` - Read / Write from storage by storage.Client
  
---


### `cmd/`
CLI command definitions using [Cobra](https://github.com/spf13/cobra). Loads `.env` via `gotenv` and wires dependencies before starting runnable modes.

---

### `cmd/serve/`
Contains the `main` subcommand bootstrapping logic (`go run . main`) and server startup wiring.

---

### `config/`
Environment-based application configuration loading.

---

### `core/`
Pure business core: domain models, ports, and services.

### `core/domains`
Domain entities, flow models, and typed application errors.

### `core/ports`
Interfaces/contracts that define boundaries between core and adapters.


### `core/services`
Business use cases orchestrating domain logic via ports.

---

### `internal/`
App assembly internals: dependency wiring, connections, logging setup.

---

### `migrations/`
migrations	SQL schema migrations with up/down scripts.

---


### `mocks/`
Auto-generated test mocks for interfaces (do not edit manually).

---

### `pkg/`
Reusable utility packages shared across layers.

---
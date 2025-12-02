## Objective
This project, "shorter-url", is a minimal, high-performance URL shortening service written in Go. It is designed to be lightweight and fast, with no external dependencies like databases or caching layers. The entire data model is stored in-memory.

## Stack
- **Language:** Go 1.22
- **Framework:** Gin
- **Storage:** In-memory map with `sync.RWMutex`
- **Containerization:** Docker, Docker Compose

## Structure
- `cmd/`: Main application entry point.
- `internal/`: Contains the core business logic, separated into `store`, `service`, and `handler` layers.
- `docs/`: API documentation (OpenAPI).
- `tests/`: (Placeholder for future integration tests)
- `.github/workflows/`: CI/CD pipelines.

## Tasks
- **Scaffolding:** Set up the initial project structure, including `go.mod`, Docker files, and basic configuration.
- **Core Logic:** Implement the URL shortening, redirection, and statistics tracking features.
- **API Endpoints:** Expose the core logic through a RESTful API using the Gin framework.
- **Authentication:** Secure the delete endpoint with simple API key authentication.
- **Documentation:** Create API documentation and a comprehensive README.
- **CI/CD:** Set up a continuous integration pipeline to ensure code quality.

## Quality Gates
- `go mod tidy`: Ensures dependencies are consistent.
- `go vet`: Analyzes the source code for potential errors.
- `go test ./...`: Runs all unit tests.
- `go build`: Ensures the project compiles successfully.

## Run Commands
- **Local:** `go run cmd/server/main.go`
- **Docker:** `docker-compose up`
- **Test:** `go test ./...`

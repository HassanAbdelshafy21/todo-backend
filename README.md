# Todo List REST API

A clean, scalable Todo List REST API built with Go, featuring SQLite storage and Docker support.

## Features

- ✅ Clean Architecture (Entity, Repository, Service, HTTP layers)
- ✅ REST API endpoints for CRUD operations
- ✅ SQLite database with migrations
- ✅ In-memory repository for testing
- ✅ Docker containerization
- ✅ CORS and middleware support
- ✅ Configurable via environment variables

## API Endpoints

| Method | Endpoint      | Description           |
|--------|---------------|-----------------------|
| GET    | `/todos`      | Get all todos         |
| GET    | `/todos/{id}` | Get todo by ID        |
| POST   | `/todos`      | Create new todo       |
| PUT    | `/todos/{id}` | Update existing todo  |
| DELETE | `/todos/{id}` | Delete todo           |

## Project Structure

```
todo-backend/
├── cmd/server/          # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── todo/            # Todo entity, service, repository interface
│   ├── http/            # HTTP handlers
│   ├── storage/         # Repository implementations (SQLite, Memory)
│   └── server/          # Server setup and middleware
├── migrations/          # Database migrations
├── scripts/             # Helper scripts
├── data/               # SQLite database file
├── Dockerfile
├── docker-compose.yml
└── Makefile
```

## Quick Start

### 1. Run with Go (Development)

```bash
# Install dependencies
go mod tidy

# Run migrations (for SQLite)
go run ./scripts/migrate.go

# Start server
go run ./cmd/server/main.go
```

### 2. Run with Make

```bash
make run      # Run migrations + start server
make migrate  # Run migrations only
```

### 3. Run with Docker

```bash
make docker
# OR
docker-compose up --build
```

## Usage Examples

### Create a Todo
```bash
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"Learn Go","description":"Build a todo API"}'
```

### Get All Todos
```bash
curl http://localhost:8080/todos
```

### Update a Todo
```bash
curl -X PUT http://localhost:8080/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"completed":true}'
```

### Delete a Todo
```bash
curl -X DELETE http://localhost:8080/todos/1
```

## Configuration

Environment variables:

- `DB_PATH`: SQLite database file path (default: `./data/todo.db`)
- `PORT`: Server port (default: `8080`)

## Development

The application is structured with clean architecture principles:

- **Entity** (`internal/todo/entity.go`): Core Todo struct
- **Repository** (`internal/todo/repository.go`): Data access interface
- **Service** (`internal/todo/service.go`): Business logic
- **HTTP** (`internal/http/handler.go`): REST API handlers
- **Server** (`internal/server/server.go`): HTTP server setup

### Testing

The project includes both SQLite and in-memory repository implementations. The in-memory version is perfect for testing without database setup.

## Docker

The included Docker setup:
- Multi-stage build for optimized image size
- SQLite support with CGO enabled
- Persistent data volume mounted to `./data`
- Runs on port 8080

## Next Steps

- Add authentication and authorization
- Implement todo categories/tags
- Add due dates and priority levels
- Create a web frontend
- Add comprehensive test suite
- Implement database connection pooling
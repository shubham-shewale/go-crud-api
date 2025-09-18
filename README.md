# Go CRUD API

A production-ready CRUD REST API for managing items, built with Go and Gin using JSON file storage.

## Features

- Clean architecture with layered design
- JSON file-based data storage with concurrency support
- Structured JSON logging
- Request validation and error handling
- Pagination support
- Health endpoints
- Graceful shutdown
- Middleware for security and observability

## API Endpoints

### Items

- `POST /api/v1/items` - Create a new item
- `GET /api/v1/items` - List items (paginated)
- `GET /api/v1/items/:id` - Get item by ID
- `PUT /api/v1/items/:id` - Update item
- `DELETE /api/v1/items/:id` - Delete item

### Health

- `GET /api/v1/livez` - Liveness check
- `GET /api/v1/readyz` - Readiness check

## Request/Response Examples

### Create Item

```bash
POST /api/v1/items
Content-Type: application/json

{
  "name": "Sample Item",
  "description": "A sample item description",
  "price": "29.99"
}
```

Response:
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Sample Item",
  "description": "A sample item description",
  "price": "29.99",
  "created_at": "2023-09-18T07:00:00Z",
  "updated_at": "2023-09-18T07:00:00Z"
}
```

### List Items

```bash
GET /api/v1/items?limit=10&offset=0
```

Response:
```json
{
  "items": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "Sample Item",
      "description": "A sample item description",
      "price": "29.99",
      "created_at": "2023-09-18T07:00:00Z",
      "updated_at": "2023-09-18T07:00:00Z"
    }
  ],
  "total": 1,
  "limit": 10,
  "offset": 0
}
```

## Validation Rules

- `name`: Required, 3-80 characters
- `description`: Optional, max 512 characters
- `price`: Required, must be a positive decimal (e.g., "12.34")
- `id`: Must be a valid UUID for path parameters

## Error Contract

All errors return a consistent JSON structure:

```json
{
  "error": {
    "code": "validation_error",
    "message": "Validation failed",
    "details": [
      {
        "field": "name",
        "message": "Name is required"
      }
    ]
  }
}
```

Error codes:
- `not_found` (404)
- `validation_error` (400)
- `conflict` (409)
- `unauthorized` (401)
- `forbidden` (403)
- `internal_error` (500)

## Running the Application

1. Copy `.env.example` to `.env` and configure
2. Start the server: `make run`

The application will automatically create the data directory and JSON file as needed.

## Configuration

Environment variables:

- `PORT`: Server port (default: 8080)
- `DATA_FILE`: Path to JSON data file (default: data/items.json)
- `LOG_LEVEL`: Logging level (debug, info, warn, error)
- `GIN_MODE`: Gin mode (release, debug)
- `READ_TIMEOUT`: Read timeout (default: 30s)
- `WRITE_TIMEOUT`: Write timeout (default: 30s)

## Makefile Commands

- `make run`: Start the server
- `make test`: Run tests
- `make lint`: Run linter

## Data Storage

Items are stored in a JSON file with the following structure:
```json
[
  {
    "id": "uuid",
    "name": "string",
    "description": "string",
    "price": "string",
    "created_at": "timestamp",
    "updated_at": "timestamp"
  }
]
```

The implementation uses file locking for concurrent access safety and atomic writes for data integrity.

## Architecture

- `cmd/api`: Application entry point
- `internal/domain`: Domain entities and errors
- `internal/service`: Business logic
- `internal/repository`: Data access layer (JSON file)
- `internal/transport/http`: HTTP handlers and routing
- `internal/config`: Configuration management
- `internal/middleware`: HTTP middleware
- `pkg/logger`: Logging utilities
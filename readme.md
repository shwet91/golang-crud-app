# Student API (Go + SQLite)

A simple REST API built with Go for managing student records.  
The service supports creating students, fetching a student by ID, and listing all students.

## Overview

This project is structured using internal packages and interfaces for clean separation of concerns:

- HTTP handlers in `internal/http/handlers`
- Storage abstraction in `internal/storage`
- SQLite implementation in `internal/storage/sqlite`
- App configuration in `internal/config`
- Shared types in `internal/types`
- JSON response helpers in `internal/utils/response`

## Tech Stack

- Go (module target: Go 1.26.1 as declared in `go.mod`)
- SQLite (`modernc.org/sqlite` driver)
- Validation: `github.com/go-playground/validator/v10`
- Config loading: `github.com/ilyakaznacheev/cleanenv`
- Logging: standard `log/slog`

## Project Structure

```text
.
├── cmd/
│   └── student-api/
│       └── main.go
├── config/
│   └── local.yaml
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── http/
│   │   └── handlers/
│   │       └── student.go
│   ├── storage/
│   │   ├── storage.go
│   │   └── sqlite/
│   │       └── sqlite.go
│   ├── types/
│   │   └── types.go
│   └── utils/
│       └── response/
│           └── response.go
├── storage/
├── go.mod
└── readme.md
```

## Features

- Create a student
- Get student by ID
- Get all students
- Basic request body validation
- SQLite table auto-creation on startup
- Graceful shutdown on interrupt/termination signal

## Configuration

The app requires a YAML config file.

Default local config (`config/local.yaml`):

```yaml
env: "dev"
storage_path: "storage/storage.db"
http_server:
	address: "localhost:8042"
```

Config fields:

- `env`: application environment (required)
- `storage_path`: path to SQLite database file (required)
- `http_server.address`: server bind address (required)

### How config is loaded

The server checks config in this order:

1. `CONFIG_PATH` environment variable
2. `-config` CLI flag

If neither is provided, startup fails.

## Getting Started

### Prerequisites

- Go installed (compatible with the module requirement in `go.mod`)

### Install dependencies

```bash
go mod tidy
```

### Run the server

Option 1: use environment variable

```bash
CONFIG_PATH=config/local.yaml go run ./cmd/student-api
```

Option 2: use CLI flag

```bash
go run ./cmd/student-api -config config/local.yaml
```

Server starts at: `http://localhost:8042`

## API Endpoints

Base URL: `http://localhost:8042`

### 1) Health / Welcome

- Method: `GET`
- Path: `/`

Response:

```text
welcome to students api
```

### 2) Create Student

- Method: `POST`
- Path: `/api/students`
- Content-Type: `application/json`

Request body:

```json
{
  "name": "Alice",
  "email": "alice@example.com",
  "age": 20
}
```

Success response (`201 Created`):

```json
{
  "id": 1
}
```

Validation/parse error response (`400 Bad Request`) shape:

```json
{
  "status-custom": "Error",
  "jssssss_error": "field Name is required field"
}
```

### 3) Get Student By ID

- Method: `GET`
- Path: `/api/students/{id}`

Success response (`200 OK`):

```json
{
  "id": 1,
  "name": "Alice",
  "email": "alice@example.com",
  "age": 20
}
```

### 4) Get All Students

- Method: `GET`
- Path: `/api/students`

Success response (`200 OK`):

```json
[
  {
    "id": 1,
    "name": "Alice",
    "email": "alice@example.com",
    "age": 20
  },
  {
    "id": 2,
    "name": "Bob",
    "email": "bob@example.com",
    "age": 22
  }
]
```

## cURL Examples

Create student:

```bash
curl -X POST http://localhost:8042/api/students \
	-H "Content-Type: application/json" \
	-d '{"name":"Alice","email":"alice@example.com","age":20}'
```

Get by ID:

```bash
curl http://localhost:8042/api/students/1
```

Get list:

```bash
curl http://localhost:8042/api/students
```

## Database

- The SQLite database file is created at the configured `storage_path`.
- The `students` table is created automatically if it does not exist.
- Schema:

```sql
CREATE TABLE IF NOT EXISTS students (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT,
	email TEXT,
	age INTEGER
);
```

## Logging & Shutdown

- Uses `log/slog` for structured logs.
- Handles graceful shutdown on `SIGINT`/`SIGTERM` with a 5-second timeout.

## Notes

- Validation currently checks that `name`, `email`, and `age` are present.
- Error response JSON keys are currently `status-custom` and `jssssss_error`.
- There is no authentication/authorization layer in the current implementation.

## Future Improvements

- Add update/delete student endpoints
- Add pagination and filtering for list endpoint
- Add unit/integration tests
- Improve validation rules (email format, age bounds)
- Standardize error response keys
- Add Docker support and CI pipeline

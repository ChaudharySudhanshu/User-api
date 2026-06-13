# User API

RESTful API built with Go to manage users with `name` and `dob` (date of birth). Age is calculated dynamically when fetching users.

## Tech Stack

- [GoFiber](https://gofiber.io/) — HTTP framework
- PostgreSQL + [SQLC](https://sqlc.dev/) — database and type-safe queries
- [Uber Zap](https://github.com/uber-go/zap) — structured logging
- [go-playground/validator](https://github.com/go-playground/validator) — request validation

## Project Structure

```
/cmd/server/main.go
/config/
/db/migrations/
/db/queries/
/db/sqlc/
/internal/
├── handler/
├── repository/
├── service/
├── routes/
├── middleware/
├── models/
└── logger/
```

## Prerequisites

- Go 1.22+
- PostgreSQL 14+ (or Docker)
- Optional: [sqlc](https://docs.sqlc.dev/en/latest/overview/install.html) to regenerate DB code
- Optional: [golang-migrate](https://github.com/golang-migrate/migrate) for local migrations

## Quick Start with Docker

```bash
docker compose up --build
```

The API will be available at `http://localhost:8080`.

## Local Setup

### 1. Start PostgreSQL

Create a database named `userapi`, or use Docker:

```bash
docker run --name userapi-db -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=userapi -p 5432:5432 -d postgres:16-alpine
```

### 2. Run migrations

```bash
migrate -path db/migrations -database "postgres://postgres:postgres@localhost:5432/userapi?sslmode=disable" up
```

### 3. Configure environment

```bash
export PORT=8080
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/userapi?sslmode=disable"
```

On Windows PowerShell:

```powershell
$env:PORT = "8080"
$env:DATABASE_URL = "postgres://postgres:postgres@localhost:5432/userapi?sslmode=disable"
```

### 4. Install dependencies and run

```bash
go mod download
go run ./cmd/server
```

## Regenerate SQLC code

After changing `db/queries/users.sql` or migrations:

```bash
sqlc generate
```

## API Endpoints

### Create User

`POST /users`

```json
{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

Response `201 Created`:

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

### Get User by ID

`GET /users/:id`

Response `200 OK`:

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 35
}
```

### Update User

`PUT /users/:id`

```json
{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

Response `200 OK`:

```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

### Delete User

`DELETE /users/:id`

Response `204 No Content`

### List All Users

`GET /users`

Response `200 OK`:

```json
[
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10",
    "age": 34
  }
]
```

### Pagination (bonus)

`GET /users?page=1&limit=10`

Response `200 OK`:

```json
{
  "data": [
    {
      "id": 1,
      "name": "Alice",
      "dob": "1990-05-10",
      "age": 34
    }
  ],
  "page": 1,
  "limit": 10,
  "total_count": 1
}
```

## Example curl commands

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","dob":"1990-05-10"}'

curl http://localhost:8080/users/1

curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Updated","dob":"1991-03-15"}'

curl http://localhost:8080/users

curl -X DELETE http://localhost:8080/users/1
```

## Testing

Run unit tests for age calculation:

```bash
go test ./internal/service/...
```

## Middleware

- `X-Request-ID` — injected on every response (generated if not provided)
- Request duration logged via Zap for every request

## Error Responses

| Status | When |
| --- | --- |
| `400` | Invalid input or validation failure |
| `404` | User not found |
| `500` | Internal server error |

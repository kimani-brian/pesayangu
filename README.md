# pesayangu backend

Gin + PostgreSQL backend with JWT authentication middleware and protected routes.

## Start PostgreSQL With YAML

Use Docker Compose to run the PostgreSQL image:

```bash
docker compose up -d
```

Stop it when needed:

```bash
docker compose down
```

## Setup

1. Copy environment template:

```bash
cp .env.example .env
```

2. Update `.env` values, especially `DATABASE_URL` and `JWT_SECRET`.
3. Create the `users` table using `migrations/0001_create_users.sql`.
4. Run the API:

```bash
go run main.go
```

## API Endpoints

- `GET /health`
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `GET /api/v1/expenses` (protected)

## Auth Header

Use Bearer token for protected routes:

```text
Authorization: Bearer <jwt_token>
```

## Example Payloads

Register:

```json
{
  "name": "Brian",
  "email": "brian@example.com",
  "password": "secret123"
}
```

Login:

```json
{
  "email": "brian@example.com",
  "password": "secret123"
}
```

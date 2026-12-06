# Podcast API

A Go REST API built with Fiber, GORM, and PostgreSQL. The database schema is migrated automatically when the application starts.

## Requirements

- Go 1.27.4 or newer
- PostgreSQL

## Configuration

Create a local environment file from the example:

```bash
cp .env.example .env
```

Set `DB_PASSWORD` to the PostgreSQL password and choose a random `JWT_SECRET` with at least 32 characters. Generate one with:

```bash
openssl rand -base64 32
```

The `.env` file is ignored by Git; `.env.example` is tracked.

## Run

Start with Air for automatic rebuilds during development:

```bash
go tool air
```

Or run the application directly:

```bash
go run ./internal/cmd
```

The server listens on the port configured by `PORT` (default: `3000`).

## API

| Method | Path | Access | Description |
| --- | --- | --- | --- |
| `GET` | `/health` | Public | Health check |
| `POST` | `/users` | Public | Register a user |
| `POST` | `/auth/login` | Public | Sign in and receive a JWT |
| `GET` | `/users` | Admin | List users |
| `GET` | `/users/:id` | Admin | Get a user |
| `DELETE` | `/users/:id` | Admin | Soft-delete a user |
| `DELETE` | `/users` | Admin | Soft-delete all users |
| `POST` | `/podcasts` | Admin | Create a podcast |
| `PUT` | `/podcasts/:id` | Admin | Update a podcast |
| `GET` | `/podcasts` | Admin | List podcasts |
| `GET` | `/podcasts/:id` | Admin | Get a podcast |
| `DELETE` | `/podcasts/:id` | Admin | Soft-delete a podcast |
| `POST` | `/categories` | Admin | Create a category |
| `PUT` | `/categories/:id` | Admin | Update a category |
| `GET` | `/categories` | Admin | List categories |
| `GET` | `/categories/:id` | Admin | Get a category |
| `DELETE` | `/categories/:id` | Admin | Soft-delete a category |

Register with a JSON body:

```json
{
  "name": "Jane Doe",
  "email": "jane@example.com",
  "password": "a-strong-password"
}
```

New accounts always have the `user` role. Passwords are stored as bcrypt hashes. Admin routes require the token returned by `/auth/login` in the `Authorization: Bearer <token>` header.

To promote an account to admin, register it first, then run this SQL in PostgreSQL:

```sql
UPDATE users SET role = 'admin' WHERE email = 'jane@example.com';
```

Sign in again after promotion to receive a token for the admin routes.

## Tests

```bash
go test ./...
go vet ./...
```
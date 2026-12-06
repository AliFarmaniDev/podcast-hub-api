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

For local browsing only, set `APP_ENV=development` and `DEV_PUBLIC_READS=true` to allow unauthenticated GET requests for users, podcasts, and categories. Write operations still require an admin token. This setting is rejected outside development; turn it off with `DEV_PUBLIC_READS=false` when finished.

## Seed development data

Set `SEED_PASSWORD` in `.env` to a password between 8 and 72 bytes. The seed command uses it for all generated accounts and stores only bcrypt hashes. Do not use this command with production data.

Run:

```bash
go run ./internal/cmd/seed
```

The command is safe to rerun: it ensures 30 seed users (the first 5 are admins), 20 seed categories, and 100 seed podcasts without deleting other records. Admin accounts use emails `seed-admin-01@example.test` through `seed-admin-05@example.test`; regular accounts use `seed-user-06@example.test` through `seed-user-30@example.test`.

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
| `GET` | `/podcasts` | Admin | Search and list podcasts |
| `GET` | `/podcasts/:id` | Admin | Get a podcast |
| `DELETE` | `/podcasts/:id` | Admin | Soft-delete a podcast |
| `GET` | `/favorites` | User | List the signed-in user's favorite podcasts |
| `POST` | `/favorites/:id` | User | Add a podcast to favorites |
| `DELETE` | `/favorites/:id` | User | Remove a podcast from favorites |
| `POST` | `/categories` | Admin | Create a category |
| `PUT` | `/categories/:id` | Admin | Update a category |
| `GET` | `/categories` | Admin | Search and list categories |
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

Podcast and category list routes support `q`, `page`, and `limit`. Podcast search matches title and description; category search matches name and description. The default page size is 20 and the maximum is 100. For example, `/podcasts?q=technology&page=1&limit=10`. Responses contain `data` and a `pagination` object with the current page and total counts.

Favorite routes require a JWT for a regular user. Add a podcast with `POST /favorites/:id`, list favorites with `GET /favorites`, and remove one with `DELETE /favorites/:id`. The ID is the podcast ID; a podcast can only appear once in a user's favorites.

## Tests

```bash
go test ./...
go vet ./...
```
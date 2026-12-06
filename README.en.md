# 🎙️ Podcast API

[فارسی](./README.md) | [English](./README.en.md)

A REST API for managing users, podcasts, and categories, built with **Go**, **Fiber**, **GORM**, and **PostgreSQL**.

## ✨ Features

- User registration and login with bcrypt-hashed passwords
- JWT authentication and role-based access for `admin` and `user`
- Create, update, retrieve, and delete podcasts and categories
- Search and pagination for podcast and category lists
- Add and remove favorite podcasts and list each user's favorites
- A landing API with a banner, the 6 latest podcasts, and up to 10 guests
- Admin management for the banner and guests, with many-to-many podcast/guest relations
- Automatic database schema migration at startup
- Idempotent development data seeder
- Unit tests and API tests using a temporary SQLite database

## 🧰 Requirements

- Go `1.27.4` or newer
- PostgreSQL

## 🚀 Getting started

1. Clone the repository and open the project directory.

2. Create a local environment file:

   ```bash
   cp .env.example .env
   ```

3. Configure the PostgreSQL connection values in `.env`, then set `JWT_SECRET` to a random value of at least 32 characters. Generate one with:

   ```bash
   openssl rand -base64 32
   ```

4. Download the dependencies:

   ```bash
   go mod download
   ```

5. Start the server:

   ```bash
   go run ./internal/cmd
   ```

By default, the server listens at `http://localhost:3000`. Set `PORT` in `.env` to use a different port. Database tables are created or updated automatically when the application starts.

For development with automatic rebuilds:

```bash
go tool air
```

### Environment variables

| Variable | Description | Example default |
| --- | --- | --- |
| `APP_ENV` | Application environment | `development` |
| `DEV_PUBLIC_READS` | Allow public GET requests in development | `false` |
| `PORT` | Server port | `3000` |
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | Database user | `postgres` |
| `DB_PASSWORD` | Database password | — |
| `DB_NAME` | Database name | `podcast` |
| `DB_SSLMODE` | PostgreSQL SSL mode | `disable` |
| `JWT_SECRET` | JWT signing key; at least 32 characters | — |
| `SEED_PASSWORD` | Shared sample-account password; 8–72 bytes | — |

> **Development warning:** With `APP_ENV=development` and `DEV_PUBLIC_READS=true`, unauthenticated GET requests for users, podcasts, and categories are allowed. This option is rejected outside development. Favorite routes and all write operations still require authentication. Keep `DEV_PUBLIC_READS=false` for normal use.

## 🌱 Sample data

Set `SEED_PASSWORD` in `.env`, then run:

```bash
go run ./internal/cmd/seed
```

The seeder creates or restores 30 users (including 5 admins), 20 categories, and 100 podcasts in a transaction. Re-running it does not delete unrelated records. Do not run the seeder against a production database.

- Sample admins: `seed-admin-01@example.test` through `seed-admin-05@example.test`
- Sample regular users: `seed-user-06@example.test` through `seed-user-30@example.test`
- The password for every sample account is the value of `SEED_PASSWORD`.

## 🔐 Authentication and roles

To register, send the following JSON body to `POST /users`:

```json
{
  "name": "Jane Doe",
  "email": "jane@example.com",
  "password": "a-strong-password"
}
```

New accounts always receive the `user` role. To log in, send the email and password to `POST /auth/login`:

```json
{
  "email": "jane@example.com",
  "password": "a-strong-password"
}
```

Send the returned token with protected requests:

```http
Authorization: Bearer <JWT>
```

Administrative operations require the `admin` role. To promote an account in a development database:

```sql
UPDATE users SET role = 'admin' WHERE email = 'jane@example.com';
```

The user's current role is loaded from the database, so the next request using that user's valid token will use the updated role.

## 📚 API routes

| Method | Path | Access | Description |
| --- | --- | --- | --- |
| `GET` | `/` | Public | Server status message |
| `GET` | `/health` | Public | Health check |
| `GET` | `/landing` | Public | Get the banner, recent podcasts, and guests |
| `POST` | `/users` | Public | Register a regular user |
| `POST` | `/auth/login` | Public | Log in and receive a JWT |
| `GET` | `/users` | Admin | List users |
| `GET` | `/users/:id` | Admin | Get a user by ID |
| `DELETE` | `/users/:id` | Admin | Soft-delete a user |
| `DELETE` | `/users` | Admin | Soft-delete all users |
| `POST` | `/podcasts` | Admin | Create a podcast |
| `PUT` | `/podcasts/:id` | Admin | Update a podcast |
| `GET` | `/podcasts` | Admin* | Search and list podcasts |
| `GET` | `/podcasts/:id` | Admin* | Get a podcast by ID |
| `DELETE` | `/podcasts/:id` | Admin | Soft-delete a podcast |
| `GET` | `/categories` | Admin* | Search and list categories |
| `GET` | `/categories/:id` | Admin* | Get a category by ID |
| `POST` | `/categories` | Admin | Create a category |
| `PUT` | `/categories/:id` | Admin | Update a category |
| `DELETE` | `/categories/:id` | Admin | Soft-delete a category |
| `GET` | `/favorites` | User | List the signed-in user's favorites |
| `POST` | `/favorites/:id` | User | Add a podcast to favorites |
| `DELETE` | `/favorites/:id` | User | Remove a podcast from favorites |
| `GET` | `/guests` | Admin | List guests |
| `GET` | `/guests/:id` | Admin | Get a guest by ID |
| `POST` | `/guests` | Admin | Create a guest |
| `PUT` | `/guests/:id` | Admin | Update a guest |
| `DELETE` | `/guests/:id` | Admin | Soft-delete a guest |
| `GET` | `/admin/banner` | Admin | Get the current banner |
| `PUT` | `/admin/banner` | Admin | Create or replace the current banner |
| `DELETE` | `/admin/banner` | Admin | Delete the current banner |

\* These read routes are public only when `DEV_PUBLIC_READS=true` in the development environment.

### Search and pagination

Podcast and category list routes accept `q`, `page`, and `limit`. The defaults are `page=1` and `limit=20`; the maximum page size is 100 records.

```text
GET /podcasts?q=technology&page=1&limit=10
GET /categories?q=technology&page=1&limit=10
```

List responses contain `data` and pagination metadata:

```json
{
  "data": [],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 0,
    "total_pages": 0
  }
}
```

### Landing page, banner, and guests

`GET /landing` is always public. It returns the configured banner (or `null` if none exists), the 6 latest podcasts, and up to 10 guests sorted by name. Each podcast in the recent list also includes its associated guests.

An admin can create or replace the single landing page banner with `PUT /admin/banner`:

```json
{
  "title": "Latest podcasts",
  "subtitle": "Conversations with new voices",
  "image_url": "https://example.com/banner.jpg",
  "link_url": "https://example.com/podcasts"
}
```

Admins manage guest profiles through `/guests`. A podcast can have multiple guests, and each guest can be linked to multiple podcasts. To set podcast associations, include `guest_ids` in the create or update podcast body:

```json
{
  "title": "A conversation about technology",
  "description": "A sample episode",
  "cover_image_url": "https://example.com/podcast.jpg",
  "user_id": 1,
  "category_id": 1,
  "guest_ids": [2, 5]
}
```

## ❤️ Favorites

Signed-in users can add podcasts to their personal favorites. The route ID is the podcast ID, and a podcast can only be saved once per user.

```bash
# Add a podcast to your favorites
curl -X POST http://localhost:3000/favorites/1 \
  -H "Authorization: Bearer <JWT>"

# List your favorite podcasts
curl http://localhost:3000/favorites \
  -H "Authorization: Bearer <JWT>"

# Remove a podcast from your favorites
curl -X DELETE http://localhost:3000/favorites/1 \
  -H "Authorization: Bearer <JWT>"
```

## 🗂️ Project structure

```text
internal/
├── cmd/           # API and seeder entry points
├── controllers/   # HTTP request handlers
├── database/      # PostgreSQL connection and migrations
├── factory/       # Sample data factories
├── middlewares/   # Role-based access middleware
├── models/        # GORM models
├── pagination/    # List query parsing
├── routes/        # API route registration
├── seeder/        # Sample data generation
├── server/        # Fiber setup and startup
└── validator/     # Input validation
```

## 🧪 Tests and static analysis

```bash
go test ./...
go vet ./...
```

Favorite API tests use an in-memory SQLite database and do not connect to the development PostgreSQL database.

## 🔒 Security notes

- `.env` contains local and sensitive values; do not commit it.
- Use a unique, random, secret `JWT_SECRET` for each environment.
- Do not enable `DEV_PUBLIC_READS` outside development.
- Do not run the seeder against a production database.

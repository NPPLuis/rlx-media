# auth service

Accounts, sign-in and roles for rlx media. It owns the `auth` PostgreSQL database and publishes every account change to Kafka.

## Layout

| Path | What is in it |
| --- | --- |
| `cmd/auth` | The entry point. |
| `internal/handlers` | HTTP layer: routes, request validation, middleware, responses. |
| `internal/services` | Business rules: registration, sessions, tokens, account changes. |
| `internal/repositories` | Database access through GORM. |
| `internal/events` | Event definitions and the relay that publishes them to Kafka. |
| `internal/models` | Database records. |
| `internal/database/databasetest` | Gives tests a fresh, migrated PostgreSQL database. |
| `migrations` | SQL migrations, embedded in the binary and applied at startup. |

## Sessions

Signing in returns two tokens.

- **Access token.** A JWT signed with HS256 that lasts 15 minutes. It carries the user ID (`sub`) and the role (`role`). Send it as `Authorization: Bearer <token>`. Other services verify it themselves with the shared `JWT_SECRET`.
- **Refresh token.** A random string that lasts 30 days and works once. `POST /auth/refresh` trades it for a new pair. Using the same refresh token twice signs the user out everywhere, since it means the token leaked.

A role change or a deleted account takes effect on other services when the current access token expires, so within 15 minutes at most.

Passwords are hashed with bcrypt and must be 8 to 72 characters.

## API

Errors have the shape `{"error": {"code": "...", "message": "...", "fields": {...}}}`. `fields` is present only for validation errors (status 422).

| Method | Path | Who | What it does |
| --- | --- | --- | --- |
| `GET` | `/healthz` | anyone | Liveness check. |
| `POST` | `/auth/register` | anyone | Create a member account. Body: `email`, `password`, `name`. Returns a session. |
| `POST` | `/auth/login` | anyone | Body: `email`, `password`. Returns a session. |
| `POST` | `/auth/refresh` | anyone | Body: `refresh_token`. Returns a new session. |
| `POST` | `/auth/logout` | anyone | Body: `refresh_token`. Revokes it. |
| `GET` | `/users/me` | member | The caller's account. |
| `PATCH` | `/users/me` | member | Change any of `name`, `bio`, `avatar_url`, `is_private`. |
| `PUT` | `/users/me/password` | member | Body: `current_password`, `new_password`. Signs out every session. |
| `DELETE` | `/users/me` | member | Delete the caller's account. |
| `GET` | `/users/:id` | anyone | A profile. A private profile shows only the name and picture, except to its owner and to administrators. |
| `GET` | `/admin/users` | admin | List accounts. Query: `q`, `role`, `sort`, `page`, `per_page`. |
| `GET` | `/admin/users/:id` | admin | One account. |
| `PATCH` | `/admin/users/:id/role` | admin | Body: `role`, either `member` or `admin`. |
| `DELETE` | `/admin/users/:id` | admin | Delete an account. |

`sort` accepts `created_at`, `name` or `email`, with a leading `-` for descending. The default is `-created_at`. `per_page` is at most 100.

The last administrator cannot be demoted or deleted.

## Events

The service publishes to the Kafka topic `auth.users`. The message key is the user ID, so the events of one user arrive in order.

| Type | When | `data` |
| --- | --- | --- |
| `user.registered` | An account is created. | The account. |
| `user.updated` | The profile or the role changes. | The account after the change. |
| `user.deleted` | An account is deleted. | `{"id": "..."}` |

```json
{
  "id": "01a21c39-e98f-7937-8c41-420c8be03021",
  "type": "user.registered",
  "occurred_at": "2026-11-27T08:58:07.118618Z",
  "data": {
    "id": "01a21c39-e98e-796e-b883-72230702ba54",
    "email": "ana@example.com",
    "name": "Ana",
    "bio": "",
    "avatar_url": "",
    "is_private": false,
    "role": "member",
    "created_at": "2026-11-27T08:58:07.118618Z",
    "updated_at": "2026-11-27T08:58:07.118618Z"
  }
}
```

The event ID and type are also sent as the `event-id` and `event-type` headers.

Events are written to an `outbox_events` table in the same transaction as the change they describe, then relayed to Kafka. An event is therefore never lost and never announces a change that was rolled back. It can be delivered more than once, so a consumer should ignore an event ID it has already handled.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `DATABASE_URL` | required | PostgreSQL connection URL. |
| `JWT_SECRET` | required | Signing secret, at least 32 characters. |
| `KAFKA_BROKERS` | `localhost:29092` | Comma-separated broker addresses. |
| `PORT` | `8081` | HTTP port. |
| `ACCESS_TOKEN_TTL` | `15m` | Lifetime of an access token. |
| `REFRESH_TOKEN_TTL` | `720h` | Lifetime of a refresh token. |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | unset | Create this administrator at startup if the email is not registered. |

`devbox shell` sets working values for local development.

## Tests

`go test ./...` runs the unit tests. The tests of registration, sessions, password changes, profile visibility, the admin routes and the outbox need PostgreSQL and are skipped unless `TEST_DATABASE_URL` is set. From the repository root:

```sh
devbox run test-db
```

This starts the databases from `docker-compose.yml` and runs every service's tests against its own one. Each test creates its own database next to the `auth` one (`auth_test_<random>`), applies the migrations and drops it at the end, so the development data is never touched. Set `AUTH_TEST_DATABASE_URL` to point the script at another server; any PostgreSQL role with the `CREATEDB` privilege works.

## Migrations

Pending migrations run when the service starts. To add one, from this directory:

```sh
migrate create -ext sql -dir migrations -seq <name>
```

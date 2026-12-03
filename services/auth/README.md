# auth service

Accounts, sign-in, roles and follows for rlx media. It owns the `auth` PostgreSQL database and publishes every account and follow change to Kafka.

## Layout

| Path | What is in it |
| --- | --- |
| `cmd/auth` | The entry point. |
| `internal/handlers` | HTTP layer: routes, request validation, middleware, responses. |
| `internal/services` | Business rules: registration, sessions, tokens, account changes, follows. |
| `internal/repositories` | Database access through GORM. |
| `internal/events` | Event definitions and the relay that publishes them to Kafka. |
| `internal/models` | Database records. |
| `internal/database/databasetest` | Gives tests a fresh, migrated PostgreSQL database. |
| `migrations` | SQL migrations, embedded in the binary and applied at startup. |

## Sessions

Signing in returns two tokens.

- **Access token.** A JWT signed with HS256 that lasts 15 minutes by default (`ACCESS_TOKEN_TTL`). It carries the user ID (`sub`), the role (`role`) and the issuer `rlxmedia-auth` (`iss`). Send it as `Authorization: Bearer <token>`. Other services verify it themselves with the shared `JWT_SECRET`.
- **Refresh token.** A random string that lasts 30 days by default (`REFRESH_TOKEN_TTL`) and works once. Only its SHA-256 hash is stored. `POST /auth/refresh` trades it for a new pair. Presenting a refresh token that was already used or revoked signs the user out everywhere, since it means the token leaked.

A role change or a deleted account takes effect on other services when the current access token expires, so within 15 minutes at most.

Passwords are hashed with bcrypt and must be 8 to 72 characters.

A session is returned as:

```json
{
  "user": {"id": "...", "email": "...", "name": "...", "bio": "", "avatar_url": "", "is_private": false, "role": "member", "created_at": "...", "updated_at": "..."},
  "access_token": "...",
  "access_expires_at": "...",
  "refresh_token": "...",
  "refresh_expires_at": "...",
  "token_type": "Bearer"
}
```

## API

Errors have the shape `{"error": {"code": "...", "message": "...", "fields": {...}}}`. `fields` is present only for validation errors (status 422).

"Signed in" means any valid access token, whatever its role. On `GET /users/:id` and its two follow lists, which visitors may read, a token that is sent must still be valid; a bad or expired one gets `401 invalid_token` instead of being treated as a visitor. The `/auth` routes ignore the `Authorization` header.

| Method | Path | Who | What it does |
| --- | --- | --- | --- |
| `GET` | `/healthz` | anyone | Liveness check. |
| `POST` | `/auth/register` | anyone | Create a member account. Body: `email`, `password`, `name`. 201 with a session. |
| `POST` | `/auth/login` | anyone | Body: `email`, `password`. Returns a session, or 401 `invalid_credentials`. |
| `POST` | `/auth/refresh` | anyone | Body: `refresh_token`. Returns a new session, or 401 `invalid_token`. |
| `POST` | `/auth/logout` | anyone | Body: `refresh_token`. Revokes it. 204, also for an unknown token. |
| `GET` | `/users/me` | signed in | The caller's account. |
| `PATCH` | `/users/me` | signed in | Change any of `name`, `bio`, `avatar_url`, `is_private`. Returns the account. |
| `PUT` | `/users/me/password` | signed in | Body: `current_password`, `new_password`. Signs out every session. 204, or 422 `wrong_password`. |
| `DELETE` | `/users/me` | signed in | Delete the caller's account. 204. |
| `GET` | `/users/:id` | anyone | A profile, with `followers_count`, `following_count` and, for a signed-in viewer other than the owner, `follow_status` (`none`, `pending` or `accepted`). See [Follows](#follows) for what a private profile shows. |
| `GET` | `/users/:id/followers` | anyone who may see the profile's details | Accepted followers. Query: `sort`, `page`, `per_page`. 403 `profile_private` otherwise. |
| `GET` | `/users/:id/following` | anyone who may see the profile's details | The people the user follows with an accepted follow. Same query. |
| `PUT` | `/users/:id/follow` | signed in | Follow, or ask to follow a private profile. Returns the follow (200); doing it again returns the same follow. |
| `DELETE` | `/users/:id/follow` | signed in | Unfollow, or withdraw a request. 204 also when there was nothing to remove; 404 `user_not_found` for an unknown user. |
| `GET` | `/users/me/follow-requests` | signed in | Requests waiting on the caller. Same query. |
| `POST` | `/users/me/follow-requests/:id/accept` | signed in | Accept the request from user `:id`. Returns the follow. |
| `DELETE` | `/users/me/follow-requests/:id` | signed in | Decline the request from user `:id`. 204. |
| `DELETE` | `/users/me/followers/:id` | signed in | Remove user `:id` from the caller's followers. 204. |
| `GET` | `/admin/users` | admin | List accounts. Query: `q`, `role`, `sort`, `page`, `per_page`. |
| `GET` | `/admin/users/:id` | admin | One account, with the email. |
| `PATCH` | `/admin/users/:id/role` | admin | Body: `role`, either `member` or `admin`. Returns the account. |
| `DELETE` | `/admin/users/:id` | admin | Delete an account. 204. |

On `GET /admin/users`, `q` matches part of the name or the email, ignoring case, and `role` is `member` or `admin`. `sort` accepts `created_at`, `name` or `email`, with a leading `-` for descending. The default is `-created_at`. `page` starts at 1; `per_page` defaults to 20 and is at most 100. Any other value of these parameters gets 400 `invalid_query`. The list is `{"data": [...], "meta": {"page", "per_page", "total"}}` of full accounts.

The last administrator cannot be demoted or deleted (409 `last_admin`).

The request fields are checked as follows; a failure is 422 `validation_failed` with a message per field.

| Field | Rule |
| --- | --- |
| `email` (register) | A valid email address, at most 254 characters. Stored trimmed and lowercase, so sign-in ignores case. |
| `password`, `new_password` | 8 to 72 characters. |
| `name` | 1 to 100 characters, not blank. Surrounding spaces are trimmed. |
| `bio` | At most 500 characters, trimmed. |
| `avatar_url` | An `http` or `https` URL of at most 2048 characters, or empty to remove the picture. |
| `role` | `member` or `admin`. |

Login, refresh, logout and the password change only require their fields to be present. A body that is not JSON of the documented shape is 400 `invalid_body`.

Error codes besides validation:

| Status | Code | When |
| --- | --- | --- |
| 400 | `invalid_body`, `invalid_query` | The body or the query cannot be read. |
| 401 | `unauthenticated` | No bearer token on a route that needs one. |
| 401 | `invalid_token` | A bad or expired access token, a refresh token that is unknown, used, expired or revoked, or a token whose account was deleted (on the `/users/me` routes and when following). |
| 401 | `invalid_credentials` | Wrong email or password. |
| 403 | `forbidden` | A non-administrator on an `/admin` route. |
| 403 | `profile_private` | The follow lists of a private profile the caller may not see. |
| 404 | `user_not_found` | An unknown user, including an ID that is not a UUID. |
| 404 | `follow_not_found` | No such follow or request. |
| 404 | `not_found` | No such route. |
| 409 | `email_taken` | The email is already registered. |
| 409 | `last_admin` | Demoting or deleting the last administrator. |
| 422 | `wrong_password` | The current password is wrong. |
| 422 | `cannot_follow_self` | Following oneself. |
| 500 | `internal_error` | Anything else; the cause is logged, not returned. |

## Follows

Members follow each other. Following a public profile takes effect at once. Following a private profile creates a pending request, which the owner accepts or declines; the follower can withdraw it with `DELETE /users/:id/follow`. When a private profile becomes public, its pending requests are accepted. Nobody can follow themselves (422 `cannot_follow_self`).

What `GET /users/:id` shows depends on the viewer:

| Viewer | Sees |
| --- | --- |
| The owner, an administrator | The whole account, including the email. |
| Anyone, on a public profile; an accepted follower, on a private one | Name, picture, bio, join date and the followers and following lists. |
| Anyone else, on a private profile | Name, picture and the two counts. |

A follow looks like this:

```json
{
  "id": "01a2361c-fe71-7af0-8211-33da945f68d2",
  "follower_id": "01a23614-a604-732b-9d0a-fdf0c250ffa9",
  "followee_id": "01a23614-a48a-727a-9496-985ecd55f4ef",
  "status": "pending",
  "created_at": "2026-12-02T09:36:39.537716Z",
  "accepted_at": null
}
```

The followers, following and request lists are `{"data": [...], "meta": {"page", "per_page", "total"}}`, where each entry is `{id, name, avatar_url, is_private, since}` and `since` is when the follow was accepted, or for a request when it was sent. `sort` accepts `date` or `name`, with a leading `-` for descending; the default is `-date`. Accepting, declining or removing a follow that does not exist is 404 `follow_not_found`.

## Events

The service publishes account events to the Kafka topic `auth.users` and follow events to `auth.follows`. The message key is the user ID or the follow ID, so the events of one user or one follow arrive in order.

| Type | When | `data` |
| --- | --- | --- |
| `user.registered` | An account is created. | The account. |
| `user.updated` | The profile or the role changes. A change that leaves the account as it was, and a password change, emit nothing. | The account after the change. |
| `user.deleted` | An account is deleted. Its follows and refresh tokens go with it, without follow events. | `{"id": "..."}` |
| `follow.created` | Someone follows or asks to follow. | The follow, with `status` `accepted` or `pending`. |
| `follow.accepted` | A request is accepted, or the profile became public. | The follow after the change. |
| `follow.deleted` | A follow or request is withdrawn, declined or removed. | The follow as it was before. |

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
| `ACCESS_TOKEN_TTL` | `15m` | Lifetime of an access token, a positive Go duration. |
| `REFRESH_TOKEN_TTL` | `720h` | Lifetime of a refresh token, a positive Go duration. |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | unset | Create an administrator named `Administrator` with these credentials at startup if the email is not registered. Set both or neither. |

`devbox shell` sets working values for local development, and `devbox run auth` runs the service on the host against the `auth-db` container (`localhost:5433`). In `docker-compose.yml` the service listens on port 8081 and seeds `admin@rlxmedia.local` unless `ADMIN_EMAIL` and `ADMIN_PASSWORD` are overridden.

## Tests

`go test ./...` runs the unit tests. The tests of registration, sessions, password changes, profile visibility, follows, the admin routes and the outbox need PostgreSQL and are skipped unless `TEST_DATABASE_URL` is set. From the repository root:

```sh
devbox run test-db
```

This starts the databases from `docker-compose.yml` and runs every service's tests against its own one. Each test creates its own database next to the `auth` one (`auth_test_<random>`), applies the migrations and drops it at the end, so the development data is never touched. Set `AUTH_TEST_DATABASE_URL` to point the script at another server; any PostgreSQL role with the `CREATEDB` privilege works.

## Migrations

Pending migrations run when the service starts. To add one, from this directory:

```sh
migrate create -ext sql -dir migrations -seq <name>
```

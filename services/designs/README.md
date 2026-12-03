# designs service

Designs for rlx media: the documents of the design editor, each made for one brand. It owns the `designs` PostgreSQL database, publishes every design change to Kafka and reads the brand events of the brands service to know who may open which brand's designs. A design can be a copy of a template from the [gallery service](../gallery/README.md).

## Layout

| Path | What is in it |
| --- | --- |
| `cmd/designs` | The entry point. |
| `internal/handlers` | HTTP layer: routes, request validation, responses. |
| `internal/services` | Business rules: roles, designs, saving and the version history, the membership copy. |
| `internal/repositories` | Database access through GORM. |
| `internal/events` | Event definitions, the relay that publishes them and the consumer of the brand events. |
| `internal/models` | Database records. |
| `internal/database/databasetest` | Gives tests a fresh, migrated PostgreSQL database. |
| `migrations` | SQL migrations, embedded in the binary and applied at startup. |

## Access

Every route except `/healthz` needs an access token from the auth service, sent as `Authorization: Bearer <token>`. The service verifies it with the shared `JWT_SECRET` and reads the user ID from `sub` and the role from `role`. A request without a bearer token gets `401 unauthenticated`; a token that does not verify (HS256, issuer `rlxmedia-auth`, with an expiry) or has expired gets `401 invalid_token`.

Access follows the caller's role on the design's brand, as the brands service reports it:

| Role | What they can do |
| --- | --- |
| `viewer` | List and open the brand's designs. |
| `editor`, `owner` | Everything a viewer can, and create, change and delete designs. |

An administrator (token role `admin`) acts as the owner of every brand the service knows, which is every brand with at least one member in its copy. Someone who is not a member gets `404 brand_not_found` on the brand routes and `404 design_not_found` on the design routes, so they cannot tell whether either exists. A member whose role is too low gets `403 forbidden`.

## API

Errors have the shape `{"error": {"code": "...", "message": "...", "fields": {...}}}`. `fields` is present only for validation errors (status 422). Lists have the shape `{"data": [...], "meta": {"page", "per_page", "total"}}`; `per_page` is at most 100 and defaults to 20; a `page` or `per_page` that is not a whole number in range is `400 invalid_query`. A body that is not valid JSON of the documented shape, including a `template_id` that is not an ID, is `400 invalid_body`. Creating answers `201` with the design, deleting answers `204` with no body. A path that matches no route is `404 not_found`; a malformed ID in a path is the not-found error of what it names.

| Method | Path | Who | What it does |
| --- | --- | --- | --- |
| `GET` | `/healthz` | anyone | Liveness check. |
| `GET` | `/brands/:brandId/designs` | viewer | The brand's designs, without their documents. Query: `q`, `sort`, `page`, `per_page`. |
| `POST` | `/brands/:brandId/designs` | editor | Create a design. Body: `name`, `width`, `height`, optional `document` and `template_id`. |
| `GET` | `/designs/:id` | viewer | One design with its document. |
| `PATCH` | `/designs/:id` | editor | Body: `version`, and any of `name`, `width`, `height`, `document`. |
| `DELETE` | `/designs/:id` | editor | Delete the design. |
| `GET` | `/designs/:id/versions` | viewer | The design's versions, the most recently saved first, without their documents. The first one holds the current state. Query: `page`, `per_page`. |
| `GET` | `/designs/:id/versions/:versionId` | viewer | One version with its document. |
| `POST` | `/designs/:id/versions/:versionId/restore` | editor | Bring a version back. Body: `version` (the design version the client last saw). Returns the design. |

`sort` accepts `name`, `created_at` or `updated_at`, with a leading `-` for descending; the default is `-updated_at`. Any other `sort` is `400 invalid_query`. `q` matches anywhere in the name, regardless of case.

A design in a list:

```json
{
  "id": "01a22700-3c1e-7b45-9d0a-6f2e8c1b4a77",
  "brand_id": "01a226f8-6a08-7c32-a783-403cff4dc1f2",
  "name": "Autumn roast, story",
  "width": 1080,
  "height": 1920,
  "version": 7,
  "template_id": null,
  "created_by": "01a21c3a-bcfd-7570-a85d-f17e0326d932",
  "updated_by": "01a21c3a-bcfd-7570-a85d-f17e0326d932",
  "created_at": "2026-11-29T14:02:11.418203Z",
  "updated_at": "2026-11-29T14:09:52.004117Z"
}
```

A single design adds `document`.

### Copies of templates

To copy a gallery template into a brand, the client reads the template from the gallery service and creates a design with its size and document, passing the template's ID as `template_id`. The designs service stores the ID as given and does not look the template up; it only says where the design came from. It is sent with every event of the design, and the gallery service counts the copy from `design.created`.

### Saving

Every design has a `version`, starting at 1. A `PATCH` must send the version the client last saw. If the stored version is different, someone else saved in between and the change is refused with `409 version_conflict`; the client should load the design again. A change that is applied bumps the version by one. A `PATCH` that changes nothing, such as an autosave of an unchanged document, keeps the version and emits no event. Documents are compared by content, so formatting and key order do not count as a change.

Concurrent saves of one design are serialized on its row, and the write itself is conditional on the version, so two saves made on the same version cannot both succeed.

### Version history

Every save is kept in the design's history, so a person can look at an earlier state and bring it back. The editor autosaves about once a second, so saves are grouped: a save extends the newest version when the same person made it, it comes straight after that version, and the version's first save was less than 10 minutes ago. Anything else starts a new version: another person, a restore, or a pause. A version holds the design's size and document as they were after its last save, and the design `version` that save produced. A design keeps its newest 50 versions; older ones are deleted as new ones are made. Creating a design records its first version, and deleting a design deletes its history.

A version in a list:

```json
{
  "id": "01a2a1c0-77d2-7f10-8c4e-2b9d0f6a1e35",
  "design_id": "01a22700-3c1e-7b45-9d0a-6f2e8c1b4a77",
  "version": 7,
  "width": 1080,
  "height": 1920,
  "saved_by": "01a21c3a-bcfd-7570-a85d-f17e0326d932",
  "restored_from": null,
  "created_at": "2026-11-29T14:02:11.418203Z",
  "saved_at": "2026-11-29T14:09:52.004117Z"
}
```

`created_at` is the version's first save and `saved_at` its last. A single version adds `document`. `404 version_not_found` means the version does not exist or belongs to another design.

A restore is a save like any other: it must send the design version the client last saw (`409 version_conflict` otherwise), it sets the design's width, height and document to the version's, bumps the design version and emits `design.updated`. The name stays as it is. The restore is recorded as a version of its own with `restored_from` set to the design version it brought back, and the next save starts a new version after it, so a restore can itself be undone by restoring the version before it. Restoring the state the design is already in changes nothing.

Designs saved before the history existed have no versions until their next save, which first records the state they had.

### Rules

- **Name:** 1 to 100 characters, not blank. Surrounding spaces are trimmed.
- **Width, height:** whole pixels from 1 to 10000.
- **Document:** a JSON object of at most 2 MiB, the editor's scene. The service stores it as sent and does not interpret it. It defaults to `{}`.
- **Template ID:** an ID, or absent. It cannot be changed later.
- **Version:** `version` is required on a `PATCH` and a restore, a whole number of at least 1.
- A request body larger than the document limit plus 64 KiB gets `413 body_too_large`.

## Events

### Published

The service publishes to the Kafka topic `designs.designs`. The message key is the design ID, so the events of one design arrive in order. The envelope is the same as the other services': `{id, type, occurred_at, data}`, with the ID and type also in the `event-id` and `event-type` headers.

| Type | When | `data` |
| --- | --- | --- |
| `design.created` | A design is created. | `id`, `brand_id`, `name`, `width`, `height`, `version`, `template_id` (or `null`), `created_by`, `updated_at` |
| `design.updated` | A save changes the design. | The same fields, after the change. |
| `design.deleted` | A design is deleted, or its brand is. | The same fields, as they were. |

The document is never sent. Events are written to an `outbox_events` table in the same transaction as the change and relayed to Kafka (the relay creates the topic if it does not exist), so they are delivered at least once; a consumer should ignore an event ID it has already handled.

### Consumed

The service reads `brands.brands` as the consumer group `designs`, from the first offset, and keeps a copy of every brand membership in its `brand_members` table. A brand created or a collaborator added a moment ago may not be in it yet; their requests get `404` until the event arrives.

| Type | What the service does |
| --- | --- |
| `brand.created` | Adds the owner as a member with the role `owner`. |
| `brand.collaborator_added`, `brand.collaborator_updated` | Stores the member with their role. |
| `brand.collaborator_removed` | Removes the member. |
| `brand.deleted` | Removes the brand's members and deletes its designs, emitting `design.deleted` for each. |

Each event ID is recorded in `processed_events` in the same transaction as its change, and an ID already recorded is skipped. The offset is committed only after that transaction, so a crash repeats an event instead of losing it. An event that fails is retried with backoff; one that can never apply (not a valid envelope, missing a brand, owner or user ID, or a collaborator event with a role other than `owner`, `editor` or `viewer`) is logged and skipped. Other brand events are ignored.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `DATABASE_URL` | required | PostgreSQL connection URL. |
| `JWT_SECRET` | required | The auth service's signing secret, at least 32 characters. |
| `KAFKA_BROKERS` | `localhost:29092` | Comma-separated broker addresses. |
| `PORT` | `8083` | HTTP port. |

`devbox run up` runs the service in Docker as `designs` on port 8083, against the `designs-db` database (PostgreSQL 17, published on `localhost:5436`). `devbox run designs` runs it on the host against the `designs-db` container.

## Tests

`go test ./...` runs the unit tests. The tests of designs, access per role, versioned saves, the version history, listings, the outbox, the brand events (a redelivered event ID is ignored) and the cascade when a brand is deleted need PostgreSQL and are skipped unless `TEST_DATABASE_URL` is set. From the repository root:

```sh
devbox run test-db
```

This starts the databases from `docker-compose.yml` and runs every service's tests against its own one. Each test creates its own database next to the `designs` one (`designs_test_<random>`), applies the migrations and drops it at the end, so the development data is never touched. Set `DESIGNS_TEST_DATABASE_URL` to point the script at another server; any PostgreSQL role with the `CREATEDB` privilege works.

## Migrations

Pending migrations run when the service starts. To add one, from this directory:

```sh
migrate create -ext sql -dir migrations -seq <name>
```

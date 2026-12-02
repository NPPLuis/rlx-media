# designs service

Designs for rlx media: the documents of the design editor, each made for one brand. It owns the `designs` PostgreSQL database, publishes every design change to Kafka and reads the brand events of the brands service to know who may open which brand's designs. A design can be a copy of a template from the [gallery service](../gallery/README.md).

## Layout

| Path | What is in it |
| --- | --- |
| `cmd/designs` | The entry point. |
| `internal/handlers` | HTTP layer: routes, request validation, responses. |
| `internal/services` | Business rules: roles, designs and saving, the membership copy. |
| `internal/repositories` | Database access through GORM. |
| `internal/events` | Event definitions, the relay that publishes them and the consumer of the brand events. |
| `internal/models` | Database records. |
| `internal/database/databasetest` | Gives tests a fresh, migrated PostgreSQL database. |
| `migrations` | SQL migrations, embedded in the binary and applied at startup. |

## Access

Every route except `/healthz` needs an access token from the auth service, sent as `Authorization: Bearer <token>`. The service verifies it with the shared `JWT_SECRET` and reads the user ID from `sub` and the role from `role`.

Access follows the caller's role on the design's brand, as the brands service reports it:

| Role | What they can do |
| --- | --- |
| `viewer` | List and open the brand's designs. |
| `editor`, `owner` | Everything a viewer can, and create, change and delete designs. |

An administrator (token role `admin`) acts as the owner of every brand the service knows. Someone who is not a member gets `404 brand_not_found` on the brand routes and `404 design_not_found` on the design routes, so they cannot tell whether either exists. A member whose role is too low gets `403 forbidden`.

## API

Errors have the shape `{"error": {"code": "...", "message": "...", "fields": {...}}}`. `fields` is present only for validation errors (status 422). Lists have the shape `{"data": [...], "meta": {"page", "per_page", "total"}}`; `per_page` is at most 100 and defaults to 20.

| Method | Path | Who | What it does |
| --- | --- | --- | --- |
| `GET` | `/healthz` | anyone | Liveness check. |
| `GET` | `/brands/:brandId/designs` | viewer | The brand's designs, without their documents. Query: `q`, `sort`, `page`, `per_page`. |
| `POST` | `/brands/:brandId/designs` | editor | Create a design. Body: `name`, `width`, `height`, optional `document` and `template_id`. |
| `GET` | `/designs/:id` | viewer | One design with its document. |
| `PATCH` | `/designs/:id` | editor | Body: `version`, and any of `name`, `width`, `height`, `document`. |
| `DELETE` | `/designs/:id` | editor | Delete the design. |

`sort` accepts `name`, `created_at` or `updated_at`, with a leading `-` for descending; the default is `-updated_at`. `q` matches the name.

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

### Rules

- **Name:** 1 to 100 characters, not blank. Surrounding spaces are trimmed.
- **Width, height:** whole pixels from 1 to 10000.
- **Document:** a JSON object of at most 2 MiB, the editor's scene. The service stores it as sent and does not interpret it. It defaults to `{}`.
- **Template ID:** an ID, or absent. It cannot be changed later.
- A request body larger than the document limit plus 64 KiB gets `413 body_too_large`.

## Events

### Published

The service publishes to the Kafka topic `designs.designs`. The message key is the design ID, so the events of one design arrive in order. The envelope is the same as the other services': `{id, type, occurred_at, data}`, with the ID and type also in the `event-id` and `event-type` headers.

| Type | When | `data` |
| --- | --- | --- |
| `design.created` | A design is created. | `id`, `brand_id`, `name`, `width`, `height`, `version`, `template_id` (or `null`), `created_by`, `updated_at` |
| `design.updated` | A save changes the design. | The same fields, after the change. |
| `design.deleted` | A design is deleted, or its brand is. | The same fields, as they were. |

The document is never sent. Events are written to an `outbox_events` table in the same transaction as the change and relayed to Kafka, so they are delivered at least once; a consumer should ignore an event ID it has already handled.

### Consumed

The service reads `brands.brands` as the consumer group `designs`, from the first offset, and keeps a copy of every brand membership in its `brand_members` table. A brand created or a collaborator added a moment ago may not be in it yet; their requests get `404` until the event arrives.

| Type | What the service does |
| --- | --- |
| `brand.created` | Adds the owner as a member with the role `owner`. |
| `brand.collaborator_added`, `brand.collaborator_updated` | Stores the member with their role. |
| `brand.collaborator_removed` | Removes the member. |
| `brand.deleted` | Removes the brand's members and deletes its designs, emitting `design.deleted` for each. |

Each event ID is recorded in `processed_events` in the same transaction as its change, and an ID already recorded is skipped. The offset is committed only after that transaction, so a crash repeats an event instead of losing it. An event that fails is retried with backoff; one that can never apply (not a valid envelope, or missing an ID) is logged and skipped. Other brand events are ignored.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `DATABASE_URL` | required | PostgreSQL connection URL. |
| `JWT_SECRET` | required | The auth service's signing secret, at least 32 characters. |
| `KAFKA_BROKERS` | `localhost:29092` | Comma-separated broker addresses. |
| `PORT` | `8083` | HTTP port. |

`devbox run designs` runs the service on the host against the `designs-db` container (`localhost:5436`).

## Tests

`go test ./...` runs the unit tests. The tests of designs, access per role, versioned saves, listings, the outbox, the brand events (a redelivered event ID is ignored) and the cascade when a brand is deleted need PostgreSQL and are skipped unless `TEST_DATABASE_URL` is set. From the repository root:

```sh
devbox run test-db
```

This starts the databases from `docker-compose.yml` and runs every service's tests against its own one. Each test creates its own database next to the `designs` one (`designs_test_<random>`), applies the migrations and drops it at the end, so the development data is never touched. Set `DESIGNS_TEST_DATABASE_URL` to point the script at another server; any PostgreSQL role with the `CREATEDB` privilege works.

## Migrations

Pending migrations run when the service starts. To add one, from this directory:

```sh
migrate create -ext sql -dir migrations -seq <name>
```

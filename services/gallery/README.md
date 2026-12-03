# gallery service

The public gallery of rlx media: designs published as templates that anyone can browse, members can like, and members can copy into their own brands. It owns the `gallery` PostgreSQL database, publishes every template change to Kafka and reads the account, brand and design events of the other services.

## Layout

| Path | What is in it |
| --- | --- |
| `cmd/gallery` | The entry point. |
| `internal/handlers` | HTTP layer: routes, request validation, responses. |
| `internal/services` | Business rules: publishing, who may change a template, likes, the copies of the other services' data. |
| `internal/repositories` | Database access through GORM. |
| `internal/events` | Event definitions, the relay that publishes them and the consumer of the other services' events. |
| `internal/models` | Database records. |
| `internal/database/databasetest` | Gives tests a fresh, migrated PostgreSQL database. |
| `migrations` | SQL migrations, embedded in the binary and applied at startup. |

## Templates

A template is a snapshot of a design at the moment it was published: its size, its document, a title, a description, a category and tags. Later edits to the design do not change the template, and the template stays when the design is deleted. One design is published at most once; to show a newer state, the template's content is replaced with `PATCH`.

| Field | Rule |
| --- | --- |
| `title` | 1 to 100 characters, not blank. Surrounding spaces are trimmed. |
| `description` | At most 1000 characters, trimmed. Optional. |
| `category` | One of `post`, `story`, `banner`, `presentation`, `print`, `other`. |
| `tags` | At most 10. Each is 1 to 40 letters, digits, spaces, hyphens or underscores, starting with a letter or digit. Stored lowercase with single spaces, sorted; duplicates are dropped. |
| `width`, `height` | Whole pixels from 1 to 10000. |
| `document` | A JSON object of at most 2 MiB, the design editor's scene. The service does not look inside it. |
| `type` | Set by the service: `design` for templates made in the design editor. |

### Publishing and copying

The service has no access to the designs database, so publishing and copying go through the web server, which holds the member's token:

1. **Publish.** The web app's publishing page (`/design/<brand>/<design>/publish`) is where members do this. The web server reads the design from the designs service (`GET /designs/:id`) and sends its size and document to `POST /templates` with the design ID. The gallery checks, against its copy of the design events and brand memberships, that the design exists and that the caller is an editor or owner of its brand. A caller who could save that document into the design anyway gains nothing by sending another one.
2. **Copy.** The web server reads the template here (`GET /templates/:id`) and creates a design from it in one of the member's brands with `POST /brands/:brandId/designs` on the designs service, passing `template_id`. The designs service checks the member's role on that brand. Its `design.created` event carries the `template_id`, and the gallery counts the copy from it. The web server replaces the template's images with gray boxes when the copy goes into another brand, since that brand cannot open the template brand's files.

### Who may do what

| Who | What they can do |
| --- | --- |
| Visitor (no token) | List and open templates, list categories and tags. |
| Member | Everything a visitor can, like and unlike templates. |
| Editor or owner of a brand | Publish that brand's designs. |
| The template's author, an editor or owner of its brand | Change and delete the template. |
| Administrator (token role `admin`) | Publish any known design, change and delete any template. |

The author keeps control of their template after leaving the brand.

## Access

Reading the gallery needs no token. Every other route needs an access token from the auth service, sent as `Authorization: Bearer <token>`. The service verifies it with the shared `JWT_SECRET` and reads the user ID from `sub` and the role from `role`. A token sent to a public route must be valid too: an expired one gets `401 invalid_token`, so the client can renew it, instead of being treated as a visitor.

## API

Errors have the shape `{"error": {"code": "...", "message": "...", "fields": {...}}}`. `fields` is present only for validation errors (status 422). Lists have the shape `{"data": [...], "meta": {"page", "per_page", "total"}}`; `per_page` is at most 100 and defaults to 20.

| Method | Path | Who | What it does |
| --- | --- | --- | --- |
| `GET` | `/healthz` | anyone | Liveness check. |
| `GET` | `/templates` | anyone | Templates, without their documents. Query below. |
| `GET` | `/templates/:id` | anyone | One template with its document. |
| `GET` | `/categories` | anyone | Every category as `{name, count}`, in the order of the table above, in one list page. |
| `GET` | `/tags` | anyone | Tags in use as `{name, count}`. Query: `q` (a prefix, normalized like a tag), `sort` (`name`, `count`, with `-` for descending; default `-count`), `page`, `per_page`. |
| `POST` | `/templates` | editor or owner of the design's brand, administrator | Publish. Body: `design_id`, `title`, `category`, `width`, `height`, `document`, optional `description` and `tags`. 201 with the template and its document. |
| `PATCH` | `/templates/:id` | author, brand editor or owner, administrator | Any of `title`, `description`, `category`, `tags` (replaces the list), and `width`, `height` and `document` together. Returns the template with its document. |
| `DELETE` | `/templates/:id` | author, brand editor or owner, administrator | Delete the template with its tags, likes and recorded copies. 204. |
| `PUT` | `/templates/:id/like` | signed in | Like. Liking twice is the same as once. Returns `{"liked", "likes_count"}`. |
| `DELETE` | `/templates/:id/like` | signed in | Take the like back. Returns `{"liked", "likes_count"}`, also when there was no like. |
| `GET` | `/designs/:designId/template` | member of the design's brand, administrator | The template published from the design, without its document, or `404 template_not_found`. A caller outside the brand gets `404 design_not_found`. |

The query of `GET /templates`:

| Parameter | What it does |
| --- | --- |
| `q` | Matches part of the title or the description, ignoring case, or a tag exactly. At most 100 characters. |
| `type` | `design`. |
| `category` | One of the categories. |
| `brand` | A brand ID. |
| `author` | An account ID. |
| `tag` | One tag, in any spelling that normalizes to it. |
| `sort` | `published_at`, `title`, `likes` (popularity) or `copies`, with a leading `-` for descending. Default `-published_at`. Equal like or copy counts are ordered by publication date in the same direction. |
| `page`, `per_page` | Pagination. |

Anything else in these parameters gets `400 invalid_query`.

A template in a list:

```json
{
  "id": "01a2a6c0-71d4-7c1e-9b0a-1f2e3d4c5b6a",
  "type": "design",
  "category": "post",
  "title": "Autumn roast post",
  "description": "A square post for the autumn blend.",
  "tags": ["autumn", "coffee"],
  "width": 1080,
  "height": 1080,
  "likes_count": 12,
  "copies_count": 3,
  "brand": {"id": "01a226f8-6a08-7c32-a783-403cff4dc1f2", "name": "Northwind Coffee", "colors": [{"name": "Roast", "hex": "#6b3e26"}]},
  "author": {"id": "01a21c3a-bcfd-7570-a85d-f17e0326d932", "name": "Sara Lindqvist", "avatar_url": ""},
  "liked": false,
  "can_edit": false,
  "published_at": "2026-12-02T10:14:03.118203Z",
  "updated_at": "2026-12-02T10:14:03.118203Z"
}
```

`liked` and `can_edit` describe the caller and are `false` for visitors. `design_id`, the design the template came from, is present only when `can_edit` is true and the design still exists. A single template adds `document`. The brand's name and the author's name come from the service's copies; right after a brand or account is created they can be empty until its event arrives.

A failed field rule is `422 validation_failed` with a message per field; a tag is reported under its index, such as `tags[2]`. Other error codes:

| Status | Code | When |
| --- | --- | --- |
| 400 | `invalid_body` | The body is not JSON of the documented shape. |
| 400 | `invalid_query` | A query parameter is not accepted. |
| 401 | `unauthenticated` | No bearer token on a route that needs one. |
| 401 | `invalid_token` | A bad or expired token, on any route. |
| 403 | `forbidden` | The caller's role on the brand is too low to publish, or the caller may not change the template. |
| 404 | `template_not_found` | An unknown template, including an ID that is not a UUID. |
| 404 | `design_not_found` | An unknown design, or the caller is not a member of its brand. |
| 404 | `not_found` | No such route. |
| 409 | `already_published` | The design already has a template. |
| 413 | `body_too_large` | The body is larger than 2 MiB plus 64 KiB. |
| 500 | `internal_error` | Anything else; the cause is logged, not returned. |

## Events

### Published

The service publishes to the Kafka topic `gallery.templates`. The message key is the template ID, so the events of one template arrive in order. The envelope is the same as the other services': `{id, type, occurred_at, data}`, with the ID and type also in the `event-id` and `event-type` headers.

| Type | When | `data` |
| --- | --- | --- |
| `template.published` | A design is published. | `id`, `design_id`, `brand_id`, `author_id`, `type`, `category`, `title`, `tags`, `width`, `height`, `likes_count`, `copies_count`, `published_at`, `updated_at` |
| `template.updated` | A change is saved. A `PATCH` that changes nothing emits nothing. | The same fields, after the change. |
| `template.deleted` | A template is deleted, or its brand or its author's account is. | The same fields, as they were. |
| `template.liked` | A member likes a template. | `template_id`, `user_id`, `likes_count` |
| `template.unliked` | A like is taken back, or the member's account is deleted. | The same fields. |

The document is never sent. Events are written to an `outbox_events` table in the same transaction as the change and relayed to Kafka, so they are delivered at least once; a consumer should ignore an event ID it has already handled.

### Consumed

The service reads `auth.users`, `brands.brands` and `designs.designs` as the consumer group `gallery`, from the first offset.

| Topic | Type | What the service does |
| --- | --- | --- |
| `auth.users` | `user.registered`, `user.updated` | Stores the account's name and picture, unless the stored copy is newer. |
| `auth.users` | `user.deleted` | Deletes the account's templates and likes, and its copy. |
| `brands.brands` | `brand.created` | Stores the brand's name and colors, and the owner as a member. |
| `brands.brands` | `brand.updated` | Stores the name and colors, unless the stored copy is newer. |
| `brands.brands` | `brand.collaborator_added`, `brand.collaborator_updated` | Stores the member with their role. |
| `brands.brands` | `brand.collaborator_removed` | Removes the member. |
| `brands.brands` | `brand.deleted` | Removes the brand, its members, its designs and its templates. |
| `designs.designs` | `design.created`, `design.updated` | Stores which brand the design belongs to. A `design.created` with a `template_id` of a known template counts one copy, once per design. |
| `designs.designs` | `design.deleted` | Forgets the design; a template published from it stays. |

Each event ID is recorded in `processed_events` in the same transaction as its change, and an ID already recorded is skipped. The offset is committed only after that transaction, so a crash repeats an event instead of losing it. An event that fails is retried with backoff, from 1 second up to 30; one that can never apply (not a valid envelope, data without the IDs it needs, or a collaborator role other than `owner`, `editor` or `viewer`) is logged and skipped. Other event types are ignored.

A design, brand or membership created a moment ago may not be in the copies yet; publishing it gets `404 design_not_found` until the event arrives.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `DATABASE_URL` | required | PostgreSQL connection URL. |
| `JWT_SECRET` | required | The auth service's signing secret, at least 32 characters. |
| `KAFKA_BROKERS` | `localhost:29092` | Comma-separated broker addresses. |
| `PORT` | `8084` | HTTP port. |

`devbox run gallery` runs the service on the host against the `gallery-db` container (`localhost:5437`). In `docker-compose.yml` the service listens on port 8084.

## Tests

`go test ./...` runs the unit tests: tag rules, change detection, event payloads, request validation and access rules. The tests of publishing, access per caller, listings with every filter and sort, likes, the outbox, the consumed events (a redelivered event ID is ignored, a stale snapshot does not win) and the cascades when a design, brand or account is deleted need PostgreSQL and are skipped unless `TEST_DATABASE_URL` is set. From the repository root:

```sh
devbox run test-db
```

Each test creates its own database next to the `gallery` one (`gallery_test_<random>`), applies the migrations and drops it at the end. Set `GALLERY_TEST_DATABASE_URL` to point the script at another server; any PostgreSQL role with the `CREATEDB` privilege works.

## Migrations

Pending migrations run when the service starts. To add one, from this directory:

```sh
migrate create -ext sql -dir migrations -seq <name>
```

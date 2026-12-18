# brands service

Brands for rlx media: each brand has a name, a logo, a color scheme, a short description, a long description, a media library of files (resources) in folders and with tags, and collaborators. It owns the `brands` PostgreSQL database and a directory of uploaded files, publishes every brand change to Kafka and reads the account events of the auth service.

## Layout

| Path | What is in it |
| --- | --- |
| `cmd/brands` | The entry point. |
| `internal/handlers` | HTTP layer: routes, request validation, uploads and downloads, responses. |
| `internal/services` | Business rules: roles, brands, logos, resources, folders and tags, collaborators, the account copy. |
| `internal/repositories` | Database access through GORM. |
| `internal/storage` | Uploaded files on disk. |
| `internal/media` | FFprobe and FFmpeg: what is inside a video, audio or image file, and video thumbnails. |
| `internal/events` | Event definitions, the relay that publishes them and the consumer of the auth events. |
| `internal/models` | Database records. |
| `internal/database/databasetest` | Gives tests a fresh, migrated PostgreSQL database. |
| `migrations` | SQL migrations, embedded in the binary and applied at startup. |

## Access

Every route except `/healthz` needs an access token from the auth service, sent as `Authorization: Bearer <token>`. The service verifies it with the shared `JWT_SECRET` (HS256, issuer `rlxmedia-auth`, with an expiry) and reads the user ID from `sub` and the role from `role`. A request without a bearer token gets `401 unauthenticated`; a token that does not verify or has expired gets `401 invalid_token`.

Each member of a brand has a role on it:

| Role | What they can do |
| --- | --- |
| `viewer` | See the brand, its files, folders, tags and collaborators, and download files. Leave the brand. |
| `editor` | Everything a viewer can, and change the name, descriptions, colors, fonts and logo, upload, rename, move, tag and delete files, and create, rename, move and delete folders. |
| `owner` | Everything an editor can, and add, change and remove collaborators and delete the brand. The person who creates a brand is its owner, and the owner cannot be changed or removed. |

An administrator (token role `admin`) acts as the owner of every brand. Someone who is not a member gets `404 brand_not_found`, so they cannot tell whether a brand exists. A member whose role is too low gets `403 forbidden`.

## API

Errors have the shape `{"error": {"code": "...", "message": "...", "fields": {...}}}`. `fields` is present only for validation errors (status 422) and is keyed by the JSON path, such as `colors[2].hex`. Lists have the shape `{"data": [...], "meta": {"page", "per_page", "total"}}`; `per_page` is at most 100 and defaults to 20; a `page` or `per_page` that is not a whole number in range is `400 invalid_query`. A body that is not valid JSON of the documented shape is `400 invalid_body`, and an upload that is not `multipart/form-data` with a `file` field is `400 invalid_body` (or `422` with a message for `file` when the field is missing). Creating answers `201` with the new record, deleting answers `204` with no body. A path that matches no route is `404 not_found`; a malformed ID in a path is the not-found error of what it names (`brand_not_found`, `resource_not_found`, `folder_not_found`, `collaborator_not_found`).

| Method | Path | Who | What it does |
| --- | --- | --- | --- |
| `GET` | `/healthz` | anyone | Liveness check. |
| `GET` | `/stats` | member | Totals over the caller's brands: `brands`, `resources`, `storage_bytes`, `collaborators` (distinct other people). |
| `GET` | `/brands` | member | The caller's brands. Query: `q`, `sort`, `page`, `per_page`. |
| `POST` | `/brands` | member | Create a brand. Body: `name`, optional `short_description` and `colors`. |
| `GET` | `/brands/:id` | viewer | One brand. |
| `PATCH` | `/brands/:id` | editor | Change any of `name`, `short_description`, `description`, `colors`, `fonts`. |
| `DELETE` | `/brands/:id` | owner | Delete the brand with its files and collaborators. |
| `GET` | `/brands/:id/logo` | viewer | The logo image. `404 logo_not_found` when the brand has none. |
| `PUT` | `/brands/:id/logo` | editor | Upload the logo, multipart field `file`. Returns the brand. |
| `DELETE` | `/brands/:id/logo` | editor | Remove the logo. Returns the brand. |
| `GET` | `/brands/:id/resources` | viewer | The brand's files. Query: `q`, `folder`, `type`, `tag`, `author`, `sort`, `page`, `per_page`. |
| `POST` | `/brands/:id/resources` | editor | Upload a file, multipart field `file`. Query: `folder_id` to upload into a folder (an unknown or malformed one is `404 folder_not_found`). |
| `GET` | `/brands/:id/resources/:resourceId/file` | viewer | Download a file. |
| `GET` | `/brands/:id/resources/:resourceId/thumbnail` | viewer | A JPEG frame of a video, at most 320 pixels wide. `404 thumbnail_not_found` when the file has none. |
| `PATCH` | `/brands/:id/resources/:resourceId` | editor | Rename or move a file. Body: any of `name`, `folder_id` (`null` for the top of the library). |
| `DELETE` | `/brands/:id/resources/:resourceId` | editor | Delete a file. |
| `POST` | `/brands/:id/resources/:resourceId/tags` | editor | Tag a file. Body: `name`. Returns the file. |
| `DELETE` | `/brands/:id/resources/:resourceId/tags/:tag` | editor | Remove a tag from a file. Returns the file. |
| `GET` | `/brands/:id/tags` | viewer | The brand's tags with the number of files carrying each. Query: `q` (start of the tag), `sort`, `page`, `per_page`. |
| `GET` | `/brands/:id/folders` | viewer | The brand's folders. Query: `parent`, `q`, `sort`, `page`, `per_page`. |
| `POST` | `/brands/:id/folders` | editor | Create a folder. Body: `name`, optional `parent_id`. |
| `GET` | `/brands/:id/folders/:folderId` | viewer | One folder with its path. |
| `PATCH` | `/brands/:id/folders/:folderId` | editor | Rename or move a folder. Body: any of `name`, `parent_id` (`null` for the top of the library). |
| `DELETE` | `/brands/:id/folders/:folderId` | editor | Delete an empty folder. |
| `GET` | `/brands/:id/collaborators` | viewer | The members, owner first, then in the order they were added. Query: `page`, `per_page`. |
| `POST` | `/brands/:id/collaborators` | owner | Body: `email`, `role` (`editor` or `viewer`). Returns the collaborator. |
| `PATCH` | `/brands/:id/collaborators/:userId` | owner | Body: `role` (`editor` or `viewer`). Returns the collaborator. |
| `DELETE` | `/brands/:id/collaborators/:userId` | owner, or the member themselves | Remove a collaborator, or leave the brand. |

`q` matches anywhere in the name of a brand, file or folder, regardless of case; on the tag list it matches the start of the tag.

Brand `sort` accepts `name`, `created_at` or `updated_at`; resource `sort` accepts `name`, `created_at` or `size`; folder `sort` accepts `name`, `created_at` or `updated_at`; tag `sort` accepts `name` or `count`. A leading `-` sorts descending. Brands default to `-updated_at`, resources to `-created_at`, folders and tags to `name`. Any change to the files or folders counts as updating the brand.

### The media library

Files sit at the top of the library or in a folder, and folders nest. The `folder` filter of the file list and the `parent` filter of the folder list take the same values:

| Value | Lists |
| --- | --- |
| absent | Everything, in every folder. Use it to search the whole library. |
| `root` | Only what sits at the top of the library. |
| a folder ID | Only what sits directly in that folder. An unknown folder is `404 folder_not_found`. |

The other file filters combine with it and with each other:

- `type` is the kind of file: `image`, `video`, `audio`, `document` or `other`. The kind is judged from the content type: `image/*`, `video/*`, `audio/*`; `text/*`, PDF, RTF and the Microsoft Office and OpenDocument formats are documents; everything else is other.
- `tag` keeps the files that carry the tag.
- `author` is an account ID and keeps the files that account uploaded.

An unknown `sort`, `type`, `folder`, `parent`, `author` or a malformed `tag` is `400 invalid_query`.

A brand in a list:

```json
{
  "id": "01a226f3-d0f1-7d5e-a3b7-0d1e3c3e7f10",
  "name": "Northwind Coffee",
  "short_description": "Coffee roasted in small batches in Oslo",
  "has_logo": true,
  "role": "owner",
  "colors": [{"name": "Roast", "hex": "#5c3a21"}, {"name": "Cream", "hex": "#f4ece1"}],
  "resource_count": 2,
  "collaborator_count": 1,
  "created_at": "2026-11-29T10:57:22.801932Z",
  "updated_at": "2026-11-29T10:57:22.953276Z"
}
```

A single brand adds `fonts`, `description`, `storage_bytes` and `owner` (`id`, `name`, `email`). Each font has `name`, `weight`, `resource_id` and, from its file, `file_name` and `content_type`; a font whose file was deleted from the library is left out. `role` is the role the caller acts with, so `owner` for an administrator. `collaborator_count` includes the owner.

A resource has `id`, `name`, `content_type`, `kind`, `size_bytes`, `folder_id` (`null` at the top of the library), `tags` (alphabetical), `uploaded_by` (`id`, `name`), `created_at`, and what FFprobe found (see [Media files](#media-files)): `duration_ms`, `width`, `height`, `has_video`, `has_audio` (each `null` when the file was not probed or the value does not apply) and `has_thumbnail`. A folder has `id`, `name`, `parent_id`, `folder_count` and `resource_count` (what sits directly in it), `created_at` and `updated_at`; a single folder adds `path`, the folders from the top of the library down to and including itself, each with `id` and `name`, for breadcrumbs. A tag in the tag list has `name` and `count`. A collaborator has `user` (`id`, `name`, `email`, `avatar_url`), `role` and `added_at`.

### Rules

- **Name:** 1 to 100 characters, not blank. Surrounding spaces are trimmed.
- **Colors:** at most 12. Each has a `name` of 1 to 40 characters and a `hex` of the form `#1a2b3c`. Hex codes are stored lowercase.
- **Fonts:** at most 24 font files, sent as a whole list like the colors. Each has a family `name` of 1 to 60 characters (trimmed), a `weight` of 100 to 900 in steps of 100, or 0 for a variable font that covers every weight, and the `resource_id` of a TTF, OTF, WOFF or WOFF2 file in the brand's library (`font/ttf`, `font/otf`, `font/woff`, `font/woff2`, judged from the content on upload). Files with the same name, regardless of case, are one family: a family has each weight once, a variable font is the only file of its family, and a file is used once. A file that is not a font of this brand is `422` with a message for `fonts[i].resource_id`. Deleting a font's file from the library takes the font off the brand; the stored list catches up the next time the fonts are saved. The fonts are not part of the brand events.
- **Short description:** plain text, at most 280 characters, shown under the logo. Optional on create.
- **Description:** the long description, a [BlockNote](https://www.blocknotejs.org) document, a JSON array of blocks, at most 512 KiB. The service stores it as sent and does not interpret the blocks.
- **Logo:** PNG, JPEG, WebP or SVG, at most `MAX_LOGO_BYTES`. The type is judged from the content, not the name or the declared type. Otherwise `415 unsupported_file`.
- **Resources:** any type, at most `MAX_UPLOAD_BYTES`, not empty. The name is the client's file name without its path or control characters, at most 255 bytes. The type is sniffed from the content and, when the content says only "binary", from the extension. QuickTime movies (`video/quicktime`) and M4A sound (`audio/mp4`) are recognized by their content; common media extensions (`.mov`, `.mkv`, `.m4a`, `.mp3`, `.wav`, `.flac`, `.ogg` and others) are known without the machine's `mime.types`. Ogg files count as audio.
- **Video and audio:** a video or audio file that FFprobe cannot read, or that has no duration, is refused with `422` and a message for `file`.
- A file over its limit gets `413 file_too_large`.
- **File names:** a rename takes 1 to 255 bytes without slashes, backslashes or control characters; surrounding spaces are trimmed. A name that breaks the rules is refused (`422`), not repaired as on upload.
- **Folders:** a name of 1 to 100 characters with the same rules, unique among the folders next to it regardless of case (`409 folder_exists`). A folder cannot move into itself or one of its subfolders (`409 folder_cycle`), and only an empty folder can be deleted (`409 folder_not_empty`), so deleting a folder never deletes files. A file or folder can only go into a folder of the same brand (`404 folder_not_found`).
- **Collaborators:** `email` is a valid email address of at most 254 characters, matched regardless of case; an email no known account has is `404 user_not_found`, and someone already on the brand is `409 already_collaborator`. Changing or removing the owner, including the owner leaving, is `409 owner_immutable`. A user ID that is not a member is `404 collaborator_not_found`.
- **Tags:** 1 to 40 letters, digits, spaces, hyphens or underscores, starting with a letter or digit. Tags are stored lowercase with runs of spaces collapsed, so `Print  Ready` and `print ready` are the same tag. Adding a tag the file already has changes nothing; a file has at most 20 tags (`409 too_many_tags`). Removing a tag the file does not have is `404 tag_not_found`.

### Media files

Every video and audio upload, and every image except SVG, is probed with FFprobe before it is saved:

- **Video:** `duration_ms`, `width` and `height` (as displayed, so a phone video recorded upright is taller than wide), `has_video` and `has_audio`. A video file holding only sound has `has_video: false` and no size. A video also gets a thumbnail: one JPEG frame, one second in (or half way through a shorter video), at most 320 pixels wide, stored next to the files and deleted with the file. A thumbnail that cannot be drawn is logged and the file is kept without one (`has_thumbnail: false`).
- **Audio:** `duration_ms`, `has_video: false`, `has_audio: true`.
- **Images:** `width` and `height` only. An image FFprobe cannot read is kept without a size.

FFprobe and FFmpeg run with a timeout of one minute, read only local files (`-protocol_whitelist file`) and open only the demuxers of common media and image formats (`-format_whitelist`), so an uploaded playlist or concat script cannot make them read other files or reach the network.

At startup the service probes the stored files that still have no details (images without a size, video and audio without a length), which are the files uploaded before probing existed and images FFprobe could not read, saves what it finds and sends `brand.resource_updated` for each file that gained details, so the video service can use them. The brand's `updated_at` does not change. A file that still cannot be read stays as it is and is tried again at the next start.

### Files

Files are stored in `STORAGE_DIR` under names the service generates, never under the client's file name. A file is written before its database row and removed again if the row cannot be saved; a deleted file is removed after the deletion commits.

Logos, downloads and thumbnails are sent with `X-Content-Type-Options: nosniff` and `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; sandbox`, so an SVG with a script inside cannot run it even when opened directly. Downloads are always `Content-Disposition: attachment`. A download answers `Range` requests with `206 Partial Content` (and `If-Modified-Since` against the upload time with `304`), so a video can be streamed and sought in by the video editor without fetching all of it.

## Events

### Published

The service publishes to the Kafka topic `brands.brands`. The message key is the brand ID, so the events of one brand arrive in order. The envelope is the same as the auth service's: `{id, type, occurred_at, data}`, with the ID and type also in the `event-id` and `event-type` headers.

| Type | When | `data` |
| --- | --- | --- |
| `brand.created` | A brand is created. | `brand_id`, `name`, `short_description`, `owner_id`, `colors`, `has_logo`, `updated_at` |
| `brand.updated` | The name, the short or long description, the colors or the logo change. | The same fields, after the change. |
| `brand.deleted` | A brand is deleted, or its owner's account is. | `brand_id` |
| `brand.collaborator_added` | A collaborator is added. | `brand_id`, `user_id`, `role` |
| `brand.collaborator_updated` | A collaborator's role changes. | `brand_id`, `user_id`, the new `role` |
| `brand.collaborator_removed` | A collaborator is removed or leaves, or their account is deleted. | `brand_id`, `user_id`, `role` |
| `brand.resource_added` | A file is uploaded. | `brand_id`, `resource_id`, `name`, `content_type`, `size_bytes`, `uploaded_by`, `folder_id`, `tags`, `duration_ms`, `width`, `height`, `has_video`, `has_audio`, `has_thumbnail` |
| `brand.resource_updated` | A file is renamed, moved, tagged or untagged, or gains its probed details at startup. | The same fields, after the change. |
| `brand.resource_removed` | A file is deleted. | `brand_id`, `resource_id` |
| `brand.folder_created` | A folder is created. | `brand_id`, `folder_id`, `name`, `parent_id` |
| `brand.folder_updated` | A folder is renamed or moved. | The same fields, after the change. |
| `brand.folder_deleted` | A folder is deleted. | `brand_id`, `folder_id` |

A rename, move or tag that changes nothing publishes nothing. Deleting a brand publishes only `brand.deleted`, not an event per file or folder.

Events are written to an `outbox_events` table in the same transaction as the change and relayed to Kafka (the relay creates the topic if it does not exist), so they are delivered at least once; a consumer should ignore an event ID it has already handled.

### Consumed

The service reads `auth.users` as the consumer group `brands`, from the first offset, and keeps a copy of each account's ID, email, name and picture in its `users` table. That copy is how a collaborator is found by email and how names are shown. An account that registered a moment ago may not be in it yet; adding it as a collaborator then fails with `404 user_not_found` until the event arrives.

| Type | What the service does |
| --- | --- |
| `user.registered`, `user.updated` | Stores the account, unless the stored copy is newer. |
| `user.deleted` | Deletes the brands the account owned with their files, removes it from every other brand and drops the copy. |

Each event ID is recorded in `processed_events` in the same transaction as its change, and an ID already recorded is skipped. The offset is committed only after that transaction, so a crash repeats an event instead of losing it. An event that fails is retried with backoff; one that can never apply (not a valid envelope, missing the account ID, or a `user.registered` or `user.updated` without an email) is logged and skipped. Other account events are ignored.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `DATABASE_URL` | required | PostgreSQL connection URL. |
| `JWT_SECRET` | required | The auth service's signing secret, at least 32 characters. |
| `STORAGE_DIR` | required | Directory for uploaded files. Created if missing; must be writable. |
| `KAFKA_BROKERS` | `localhost:29092` | Comma-separated broker addresses. |
| `PORT` | `8082` | HTTP port. |
| `MAX_UPLOAD_BYTES` | `104857600` (100 MiB) | Largest resource file. |
| `MAX_LOGO_BYTES` | `5242880` (5 MiB) | Largest logo. |
| `FFPROBE_PATH` | `ffprobe` | FFprobe, by path or by name on the `PATH`. The service does not start without it. |
| `FFMPEG_PATH` | `ffmpeg` | FFmpeg, the same way. |

`devbox run up` runs the service in Docker as `brands` on port 8082, against the `brands-db` database (PostgreSQL 17, published on `localhost:5435`). There the files live in the `brands-files` volume, mounted at `/data`; the image is Alpine with its `ffmpeg` package. On the host, devbox provides FFmpeg (`ffmpeg-headless`). `devbox run brands` runs the service on the host against the `brands-db` container (`localhost:5435`) and stores files in `services/brands/.data` (or `STORAGE_DIR` when it is set), which git ignores.

## Tests

`go test ./...` runs the unit tests. The tests of brands, access per role, collaborators, files and logos on disk, listings, stats, folders (nesting, cycles, deleting only when empty), renaming, moving and tagging files, the library filters, the outbox, the account events (a redelivered event ID is ignored) and the cascade when an account is deleted, brand fonts (font files only, from the same brand, dropped with their file), and media uploads (probed details, thumbnails, refused media, thumbnails deleted with their file and brand, probing the stored files at startup, with a fake in place of FFmpeg) need PostgreSQL and are skipped unless `TEST_DATABASE_URL` is set. From the repository root:

```sh
devbox run test-db
```

This starts the databases from `docker-compose.yml` and runs every service's tests against its own one. Each test creates its own database next to the `brands` one (`brands_test_<random>`), applies the migrations and drops it at the end, and stores files in a temporary directory, so the development data is never touched. Set `BRANDS_TEST_DATABASE_URL` to point the script at another server; any PostgreSQL role with the `CREATEDB` privilege works.

The tests in `internal/media` run the real FFprobe and FFmpeg on files they generate, including a playlist that must be refused; they are skipped when FFmpeg is not on the `PATH`, so run them through devbox (`devbox run test`).

## Migrations

Pending migrations run when the service starts. To add one, from this directory:

```sh
migrate create -ext sql -dir migrations -seq <name>
```

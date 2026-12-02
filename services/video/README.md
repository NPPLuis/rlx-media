# video service

Video projects for rlx media: the timelines of the video editor, each made for one brand. It owns the `video` PostgreSQL database, checks every timeline against the rules below before storing it, publishes every project change to Kafka and reads the brand events of the brands service to know who may open which brand's projects and which video, audio and image files each brand has.

The files themselves stay in the brands service's media library, which probes them with FFprobe when they are uploaded; this service keeps a copy of what it announced (name, kind, length, size, streams) to check the clips of a timeline and to list the files the editor can use. The web app's video editor reads and saves projects here and lists the media from here; the export to a video file is not built yet.

## Layout

| Path | What is in it |
| --- | --- |
| `cmd/video` | The entry point. |
| `internal/handlers` | HTTP layer: routes, request validation, responses. |
| `internal/services` | Business rules: roles, projects and saving, the membership copy, the media copy and listing. |
| `internal/timeline` | The timeline document, its rules, and the check of its clips against the brand's files. |
| `internal/repositories` | Database access through GORM. |
| `internal/events` | Event definitions, the relay that publishes them and the consumer of the brand events. |
| `internal/models` | Database records. |
| `internal/database/databasetest` | Gives tests a fresh, migrated PostgreSQL database. |
| `migrations` | SQL migrations, embedded in the binary and applied at startup. |

## Access

Every route except `/healthz` needs an access token from the auth service, sent as `Authorization: Bearer <token>`. The service verifies it with the shared `JWT_SECRET` and reads the user ID from `sub` and the role from `role`.

Access follows the caller's role on the project's brand, as the brands service reports it:

| Role | What they can do |
| --- | --- |
| `viewer` | List and open the brand's projects, and list its media. |
| `editor`, `owner` | Everything a viewer can, and create, change and delete projects. |

An administrator (token role `admin`) acts as the owner of every brand the service knows. Someone who is not a member gets `404 brand_not_found` on the brand routes and `404 project_not_found` on the project routes, so they cannot tell whether either exists. A member whose role is too low gets `403 forbidden`.

## API

Errors have the shape `{"error": {"code": "...", "message": "...", "fields": {...}}}`. `fields` is present only for validation errors (status 422). Lists have the shape `{"data": [...], "meta": {"page", "per_page", "total"}}`; `per_page` is at most 100 and defaults to 20.

| Method | Path | Who | What it does |
| --- | --- | --- | --- |
| `GET` | `/healthz` | anyone | Liveness check. |
| `GET` | `/brands/:brandId/projects` | viewer | The brand's projects, without their timelines. Query: `q`, `sort`, `page`, `per_page`. |
| `POST` | `/brands/:brandId/projects` | editor | Create a project. Body: `name`, `width`, `height`, optional `fps` and `document`. |
| `GET` | `/brands/:brandId/media` | viewer | The brand's files a timeline can use. Query: `q`, `kind`, `sort`, `page`, `per_page`. |
| `GET` | `/projects/:id` | viewer | One project with its timeline. |
| `PATCH` | `/projects/:id` | editor | Body: `version`, and any of `name`, `width`, `height`, `fps`, `document`. |
| `DELETE` | `/projects/:id` | editor | Delete the project. |

`sort` accepts `name`, `created_at`, `updated_at` or `duration`, with a leading `-` for descending; the default is `-updated_at`. `q` matches the name.

A project in a list:

```json
{
  "id": "01a22b10-5f3e-7d21-8c4b-2e9a7f0c3d18",
  "brand_id": "01a226f8-6a08-7c32-a783-403cff4dc1f2",
  "name": "Autumn roast, reel",
  "width": 1080,
  "height": 1920,
  "fps": 30,
  "duration": 15000,
  "version": 4,
  "created_by": "01a21c3a-bcfd-7570-a85d-f17e0326d932",
  "updated_by": "01a21c3a-bcfd-7570-a85d-f17e0326d932",
  "created_at": "2026-12-02T10:14:05.118203Z",
  "updated_at": "2026-12-02T10:31:40.904117Z"
}
```

`duration` is where the timeline's last item ends, in milliseconds; the service works it out from the timeline on every save. A single project adds `document`.

### Media

`GET /brands/:brandId/media` lists the brand's files that can go on a timeline: videos and sound with a known length, and images with a known size. Documents, SVG images (the export draws raster images only) and files uploaded before the brands service probed media are left out. `kind` is `video`, `audio` or `image`; `sort` accepts `name`, `added_at`, `duration` or `size_bytes`, with a leading `-` for descending, and defaults to `-added_at`; `q` matches the name.

```json
{
  "id": "01a226fa-11b2-7c44-9e10-3f6d2a8b5c90",
  "brand_id": "01a226f8-6a08-7c32-a783-403cff4dc1f2",
  "name": "Roasting, close up.mp4",
  "content_type": "video/mp4",
  "kind": "video",
  "size_bytes": 18350012,
  "duration_ms": 12480,
  "width": 1920,
  "height": 1080,
  "has_video": true,
  "has_audio": true,
  "has_thumbnail": true,
  "added_at": "2026-12-02T10:02:11.540218Z"
}
```

`id` is the file's ID in the brands service: it is the `resource_id` of a clip, and the file and its thumbnail are fetched from the brands service under that ID. The details are what FFprobe found (see the [brands service README](../brands/README.md#media-files)); a video holding only sound has `has_video: false` and no size. A file uploaded a moment ago appears once the brands event arrives.

### Saving

Every project has a `version`, starting at 1. A `PATCH` must send the version the client last saw. If the stored version is different, someone else saved in between and the change is refused with `409 version_conflict`; the client should load the project again. A change that is applied bumps the version by one. A `PATCH` that changes nothing, such as an autosave of an unchanged timeline, keeps the version and emits no event. Timelines are compared by content, so formatting and key order do not count as a change.

Concurrent saves of one project are serialized on its row, and the write itself is conditional on the version, so two saves made on the same version cannot both succeed.

### Project rules

- **Name:** 1 to 100 characters, not blank. Surrounding spaces are trimmed.
- **Width, height:** the output frame in pixels, even numbers from 16 to 4096 (H.264 needs even sides).
- **Frame rate (`fps`):** 24, 25, 30, 50 or 60. It defaults to 30.
- **Document:** the timeline, a JSON object of at most 2 MiB that follows the rules below. It defaults to `{"tracks": []}`.
- A request body larger than the document limit plus 64 KiB gets `413 body_too_large`.

## The timeline

All times are whole milliseconds. A timeline holds tracks, and each track holds items of one kind. Earlier tracks are drawn above later ones.

```json
{
  "tracks": [
    {
      "id": "titles", "kind": "text", "name": "Titles",
      "items": [
        {"id": "t1", "type": "text", "start": 0, "end": 2500, "text": "Autumn roast",
         "x": 0.5, "y": 0.8, "size": 72, "color": "#ffffff", "weight": 600, "align": "center",
         "fade_in": 300, "fade_out": 300}
      ]
    },
    {
      "id": "main", "kind": "video", "name": "Video",
      "items": [
        {"id": "c1", "type": "clip", "resource_id": "01a226fa-11b2-7c44-9e10-3f6d2a8b5c90", "media": "video",
         "start": 0, "end": 6000, "offset": 1500, "volume": 1},
        {"id": "c2", "type": "clip", "resource_id": "01a226fa-4d0c-7e18-a2b3-7c9e1f4a6d21", "media": "video",
         "start": 6000, "end": 12000, "transition": {"kind": "dissolve", "duration": 500}},
        {"id": "logo", "type": "clip", "resource_id": "01a226fa-8a7e-7f02-b6c1-0d4e3b2a9f87", "media": "image",
         "start": 12000, "end": 15000, "transition": {"kind": "fade", "duration": 400}}
      ]
    },
    {
      "id": "music", "kind": "audio", "name": "Music",
      "items": [
        {"id": "m1", "type": "clip", "resource_id": "01a226fa-c3f1-7a90-8e2d-5b6c7d8e9f01", "media": "audio",
         "start": 0, "end": 15000, "volume": 0.6, "fade_in": 1000, "fade_out": 2000}
      ]
    }
  ]
}
```

### Tracks

| Field | Rule |
| --- | --- |
| `id` | Required. 1 to 64 letters, digits, `-` or `_`, unique across every track and item of the timeline. |
| `kind` | Required. `video` (clips of videos and images), `audio` (sound) or `text` (texts over the picture). |
| `name` | Required. 1 to 50 characters, not blank. |
| `muted` | Optional, `true` or `false`. Video and audio tracks only. |
| `hidden` | Optional, `true` or `false`. Video and text tracks only. |
| `items` | Required. A list of at most 500 items. |

A timeline has at most 20 tracks.

### Items

Every item has an `id` (same rule as a track's), a `type`, a `start` and an `end`. `start` is from 0 and `end` up to four hours (14 400 000), and **an item must end after it starts**. Items on the same track may touch but may not overlap; the list does not have to be in time order.

**Clips** (`"type": "clip"`, on video and audio tracks):

| Field | Rule |
| --- | --- |
| `resource_id` | Required. The ID of a file in the brand's media library (see [Clips and files](#clips-and-files)). |
| `media` | Required. On a video track `video` or `image`; on an audio track `audio`, or `video` for the sound of a video file. |
| `offset` | Optional, default 0. Where in the source file the clip begins. Not for images. |
| `volume` | Optional, from 0 to 2, default 1. Not for images. |
| `transition` | Video tracks only, optional. How the clip comes in: `{"kind", "duration"}`. |
| `fade_in`, `fade_out` | Audio tracks only, optional. Together no longer than the clip. |

A transition's `kind` is `fade`, `dissolve`, `wipe` or `slide`, and its `duration` is 100 to 5000 and no longer than the clip. It covers the start of the clip. A `fade` comes in from what is below the track (black on the lowest one) and can go anywhere. The others come from the previous clip on the same track, which must end exactly where this one starts and be at least as long as the transition; the web editor draws them over that clip's last frame. A `dissolve` raises the clip's opacity, a `wipe` uncovers it from left to right and a `slide` pushes the previous clip out to the left.

**Texts** (`"type": "text"`, on text tracks):

| Field | Rule |
| --- | --- |
| `text` | Required. 1 to 500 characters, not blank. |
| `x`, `y` | Required. The centre of the text as a fraction of the frame, from 0 to 1. |
| `size` | Required. Font size in pixels of the output frame, 8 to 1000. |
| `color` | Required. A hex color such as `#ffffff`. |
| `background` | Optional. A hex color for a box behind the text. |
| `weight` | Optional. 400 or 600, default 400. |
| `align` | Optional. `left`, `center` or `right`, default `center`. |
| `fade_in`, `fade_out` | Optional. Together no longer than the text. |

### Clips and files

Every clip is checked against the service's copy of the brand's files:

- The file must be a video, audio or image file of the project's brand. A file of another brand, a document, an SVG image or a file not yet announced by the brands service is refused.
- `media` must be what the file is: `video` for a video file (also on an audio track), `audio` for sound, `image` for an image.
- A video on a video track must have a picture (`has_video`), and a video on an audio track must have sound (`has_audio`).
- A video or sound file must have a known length and an image a known size; a file uploaded before probing must be uploaded again.
- A video or sound clip must end within its file: `offset` + (`end` - `start`) is at most the file's `duration_ms`.

These checks run when a project is created with a timeline and when a save changes the timeline. A save that sends the stored timeline again, such as a rename or an autosave of an unchanged timeline, is not refused because a file it uses was deleted since; the editor should show such clips as missing.

Unknown fields are refused. A timeline that breaks a rule gets `422 validation_failed` with one message per problem (at most 50), keyed by the path of the value:

```json
{"error": {"code": "validation_failed", "message": "some fields are invalid", "fields": {
  "document.tracks[1].items[0].end": "must be after start",
  "document.tracks[1].items[2].start": "overlaps another item on this track"
}}}
```

## Events

### Published

The service publishes to the Kafka topic `video.projects`. The message key is the project ID, so the events of one project arrive in order. The envelope is the same as the other services': `{id, type, occurred_at, data}`, with the ID and type also in the `event-id` and `event-type` headers.

| Type | When | `data` |
| --- | --- | --- |
| `project.created` | A project is created. | `id`, `brand_id`, `name`, `width`, `height`, `fps`, `duration`, `version`, `created_by`, `updated_at` |
| `project.updated` | A save changes the project. | The same fields, after the change. |
| `project.deleted` | A project is deleted, or its brand is. | The same fields, as they were. |

The timeline is never sent. Events are written to an `outbox_events` table in the same transaction as the change and relayed to Kafka, so they are delivered at least once; a consumer should ignore an event ID it has already handled.

### Consumed

The service reads `brands.brands` from the first offset as two consumer groups. The group `video` keeps a copy of every brand membership in its `brand_members` table. A brand created or a collaborator added a moment ago may not be in it yet; their requests get `404` until the event arrives.

| Type | What the service does |
| --- | --- |
| `brand.created` | Adds the owner as a member with the role `owner`. |
| `brand.collaborator_added`, `brand.collaborator_updated` | Stores the member with their role. |
| `brand.collaborator_removed` | Removes the member. |
| `brand.deleted` | Removes the brand's members and deletes its projects, emitting `project.deleted` for each. |

The group `video-media` keeps a copy of the brands' video, audio and image files in its `media` table. The kind is judged from `content_type`: `video/*` is a video, `audio/*` and `application/ogg` are sound, and `image/*` other than SVG is an image; other files are not kept.

| Type | What the service does |
| --- | --- |
| `brand.resource_added`, `brand.resource_updated` | Stores the file with its name, type, size and probed details. A file seen before keeps the time it was first added. |
| `brand.resource_removed` | Removes the file. |
| `brand.deleted` | Removes the brand's files. |

Each group records the event IDs it handled in `processed_events`, keyed by group and ID, in the same transaction as its change, and an ID the group already recorded is skipped. Because each group keeps its own record, a group added later replays every brand event from the start. The offset is committed only after that transaction, so a crash repeats an event instead of losing it. An event that fails is retried with backoff; one that can never apply (not a valid envelope, or missing an ID) is logged and skipped. Other brand events are ignored.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `DATABASE_URL` | required | PostgreSQL connection URL. |
| `JWT_SECRET` | required | The auth service's signing secret, at least 32 characters. |
| `KAFKA_BROKERS` | `localhost:29092` | Comma-separated broker addresses. |
| `PORT` | `8086` | HTTP port. |

`devbox run video` runs the service on the host against the `video-db` container (`localhost:5438`).

## Tests

`go test ./...` runs the unit tests, including every timeline rule and the check of clips against files. The tests of projects, access per role, versioned saves, listings, the outbox, the brand events for members and media (a redelivered event ID is ignored), the media list, the timeline check against stored files and the cascade when a brand is deleted need PostgreSQL and are skipped unless `TEST_DATABASE_URL` is set. From the repository root:

```sh
devbox run test-db
```

This starts the databases from `docker-compose.yml` and runs every service's tests against its own one. Each test creates its own database next to the `video` one (`video_test_<random>`), applies the migrations and drops it at the end, so the development data is never touched. Set `VIDEO_TEST_DATABASE_URL` to point the script at another server; any PostgreSQL role with the `CREATEDB` privilege works.

## Migrations

Pending migrations run when the service starts. To add one, from this directory:

```sh
migrate create -ext sql -dir migrations -seq <name>
```

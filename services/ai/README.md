# ai service

Generative AI for rlx media: images, videos and voice made from a prompt for a brand, and subtitles transcribed from a brand's video or sound file. It owns the `ai` PostgreSQL database and a directory of generated files, sends each job to the provider configured for its kind from background workers, publishes every job change to Kafka and reads the brand events of the brands service to know who may use which brand and what the brand looks like.

Images and videos follow the brand: the service adds the brand's name, short description and colors to the prompt before sending it (see [Prompts](#prompts)). The results stay here until the web app, which holds the caller's session, saves one to the brand's files in the brands service and records which file it became. The service cannot read the brands service's files either, so for subtitles the web app hands the file to transcribe over the same way (see [Subtitles](#subtitles)).

The assistant and the web pages for generation are not built yet.

## Layout

| Path | What is in it |
| --- | --- |
| `cmd/ai` | The entry point. |
| `internal/handlers` | HTTP layer: routes, request validation, responses. |
| `internal/services` | Business rules: roles, jobs, the workers that run them, the brand and membership copy. |
| `internal/providers` | The provider interface and the OpenAI provider. |
| `internal/media` | Takes the sound out of a file with FFmpeg before it is transcribed. |
| `internal/prompts` | What is sent to a provider: the prompt with the brand added. |
| `internal/storage` | The generated files and the files handed over to be transcribed, on disk. |
| `internal/repositories` | Database access through GORM. |
| `internal/events` | Event definitions, the relay that publishes them and the consumer of the brand events. |
| `internal/models` | Database records. |
| `internal/database/databasetest` | Gives tests a fresh, migrated PostgreSQL database. |
| `migrations` | SQL migrations, embedded in the binary and applied at startup. |

## Access

Every route except `/healthz` needs an access token from the auth service, sent as `Authorization: Bearer <token>`. The service verifies it with the shared `JWT_SECRET` and reads the user ID from `sub` and the role from `role`.

Access follows the caller's role on the job's brand, as the brands service reports it:

| Role | What they can do |
| --- | --- |
| `viewer` | List and open the brand's jobs and download their results. |
| `editor`, `owner` | Everything a viewer can, and start, save and delete jobs and hand over a subtitle job's file. |

An administrator (token role `admin`) acts as the owner of every brand the service knows. Someone who is not a member gets `404 brand_not_found` on the brand routes and `404 job_not_found` on the job routes, so they cannot tell whether either exists. A member whose role is too low gets `403 forbidden`.

## API

Errors have the shape `{"error": {"code": "...", "message": "...", "fields": {...}}}`. `fields` is present only for validation errors (status 422). Lists have the shape `{"data": [...], "meta": {"page", "per_page", "total"}}`; `per_page` is at most 100 and defaults to 20.

| Method | Path | Who | What it does |
| --- | --- | --- | --- |
| `GET` | `/healthz` | anyone | Liveness check. |
| `GET` | `/capabilities` | anyone signed in | Each kind of generation and whether it is configured. |
| `GET` | `/brands/:brandId/jobs` | viewer | The brand's jobs. Query: `kind`, `status`, `sort` (`created_at` or `-created_at`, the default), `page`, `per_page`. |
| `POST` | `/brands/:brandId/jobs` | editor | Start a job. Body below. |
| `GET` | `/jobs/:id` | viewer | One job. |
| `PUT` | `/jobs/:id/source` | editor | Hand over the file a subtitle job transcribes, as the raw request body. See [Subtitles](#subtitles). |
| `GET` | `/jobs/:id/file` | viewer | Download the result, as an attachment named after the prompt. Ranges work. `409 job_not_done` until it is done. |
| `PUT` | `/jobs/:id/resource` | editor | Record the brands file the result was saved as. Body: `resource_id`. Once per job: a second call gets `409 already_saved`. |
| `DELETE` | `/jobs/:id` | editor | Delete the job and its result. A job still running is abandoned and its result thrown away. |

### Capabilities

```json
{"kinds": [
  {"kind": "image", "configured": true, "provider": "openai"},
  {"kind": "video", "configured": false, "provider": null},
  {"kind": "voice", "configured": true, "provider": "openai", "voices": ["alloy", "ash", "..."]},
  {"kind": "subtitles", "configured": true, "provider": "openai", "formats": ["srt", "vtt"]}
]}
```

A kind is configured when its `*_PROVIDER` variable names a provider (see [Configuration](#configuration)). Starting a job of a kind that is not configured gets `503 not_configured`; nothing is generated and nothing is stored. The service starts and serves everything else without any provider.

### Starting a job

| Field | Kinds | Rules |
| --- | --- | --- |
| `kind` | all | `image`, `video`, `voice` or `subtitles`. |
| `prompt` | all | What to make, or for `voice` the text to read. Not blank after trimming; at most 2000 characters for images and videos and 4096 for voice. For `subtitles` it is optional: names and words the transcription should spell right, at most 500 characters. |
| `size` | `image` | `square` (the default, 1024×1024), `portrait` (1024×1536) or `landscape` (1536×1024). |
| `orientation` | `video` | `landscape` (the default, 1280×720) or `portrait` (720×1280). |
| `seconds` | `video` | `4` (the default), `8` or `12`. |
| `voice` | `voice` | One of the provider's voices from `/capabilities`; the first is the default. |
| `source` | `subtitles` | Required. The brands file to transcribe: `resource_id`, `name` (not blank, at most 255 bytes, no control characters) and `size_bytes` (1 to 536870912), as the brands service lists them. |
| `format` | `subtitles` | `srt` (the default, SubRip) or `vtt` (WebVTT). |
| `language` | `subtitles` | The language spoken, as a two-letter ISO 639-1 code such as `en`. Left out, the provider tells. |

A setting given for another kind is a validation error (`"size": "does not apply to a voice"`). The answer is `201` with the job, queued, or for subtitles `waiting` for its file.

### A job

```json
{
  "id": "…", "brand_id": "…", "kind": "image",
  "prompt": "A cup of coffee on a wooden table",
  "full_prompt": "A cup of coffee on a wooden table\n\nThis is for the brand “Northwind Coffee”. …",
  "options": {"size": "landscape"},
  "provider": "openai",
  "status": "done", "progress": 1, "error": null,
  "content_type": "image/png", "size_bytes": 1843021,
  "file_name": "A cup of coffee on a wooden table.png",
  "resource_id": null,
  "source": null,
  "created_by": "…", "created_at": "…", "started_at": "…", "finished_at": "…"
}
```

`status` goes from `queued` to `running` and ends as `done` or `failed`; a subtitle job starts as `waiting` until its file is handed over. `progress` runs from 0 to 1 while the provider reports it (videos); images and voice jump from 0 to 1. A failed job's `error` says why in plain words: the prompt was refused under the provider's content rules, the provider refused the request (with its message), the API key was not accepted, the rate limit or quota was reached, the provider failed or could not be reached, the generation took longer than `JOB_TIMEOUT_MINUTES`, the result was larger than 512 MB, or the service restarted during the job; for subtitles also that the file has no sound, could not be read as a video or sound recording, holds no speech, is too long for the provider, or was not handed over within an hour. `file_name` is set once the job is done: the start of the prompt, or for subtitles the name of the transcribed file, with the extension of the result (`.png`, `.mp4`, `.mp3`, `.srt`, `.vtt`). `source` is the file a subtitle job transcribes (`resource_id`, `name`, `size_bytes`) and `null` for the other kinds. `resource_id` is the brands file the result was saved as, and goes back to `null` when that file is deleted.

### Subtitles

A subtitle job transcribes one of the brand's files. The web app, which can read the brands service's files with the caller's session, makes it in two steps:

1. `POST /brands/:brandId/jobs` with `kind: "subtitles"` and the file's `source`. The job is `waiting`.
2. `PUT /jobs/:id/source` with the file's bytes as the body, streamed from `GET /brands/:brandId/resources/:resourceId/file` of the brands service. The body must be exactly `source.size_bytes` long, otherwise `422` with `fields.file`; nothing is kept. The answer is `200` with the job, now `queued`. A job that is not waiting any more gets `409 job_not_waiting`.

A job that waits more than an hour for its file fails. The worker takes the first sound stream out of the file with FFmpeg (mono AAC, 16 kHz, 32 kbit/s, so about 100 minutes fit in the 25 MB the OpenAI endpoint accepts), sends it to the provider with the prompt and the language, and stores the SRT or WebVTT file it returns as the result. The handed-over file is removed when the job ends.

### Workers

`AI_WORKERS` workers take queued jobs oldest first. A job that was running when the service stopped is marked failed at the next start instead of being sent again, since every run is a paid call to the provider. Every ten minutes the service fails the subtitle jobs that have waited more than an hour for their file, and removes generated files whose job is gone, such as those deleted with their brand, and handed-over files no unfinished job needs.

## Prompts

For images and videos the service sends the prompt followed by the brand:

```
A cup of coffee on a wooden table

This is for the brand “Northwind Coffee”. About the brand: Coffee roasted in small batches in Oslo.
Brand colors: Roast #5C3A21, Cream #F4ECE1, Ember #C8743A, Fjord #2E4A62.
Follow the brand's look and use these colors where they fit.
```

Line breaks in the brand's name and description are folded, and lines without a value are left out. A voice job's text is read as written. A subtitle job sends the brand's name and then the person's words (`Northwind Coffee. Ingrid Dahl, Grünerløkka`), since a transcription prompt only guides spelling and style. The text sent is stored with the job as `full_prompt`.

## Providers

Each kind is served by the provider its variable names, behind the `providers.Generator` interface; adding a provider means implementing it and accepting its name in `internal/config`. The only provider so far is `openai`:

| Kind | Endpoint | Model (variable) |
| --- | --- | --- |
| `image` | `POST /images/generations` | `gpt-image-1` (`OPENAI_IMAGE_MODEL`) |
| `video` | `POST /videos`, then `GET /videos/:id` every 5 seconds until it completes, then `GET /videos/:id/content` | `sora-2` (`OPENAI_VIDEO_MODEL`) |
| `voice` | `POST /audio/speech`, MP3 | `gpt-4o-mini-tts` (`OPENAI_VOICE_MODEL`) |
| `subtitles` | `POST /audio/transcriptions` with `response_format` `srt` or `vtt` | `whisper-1` (`OPENAI_SUBTITLE_MODEL`; the model must answer in SRT and WebVTT, which the `gpt-4o` transcription models do not) |

## Events

### Published

The service publishes to the Kafka topic `ai.jobs`. The message key is the job ID, so the events of one job arrive in order. The envelope is the same as the other services': `{id, type, occurred_at, data}`, with the ID and type also in the `event-id` and `event-type` headers.

| Type | When | `data` |
| --- | --- | --- |
| `job.created` | A job is started. | `id`, `brand_id`, `kind`, `provider`, `status`, `content_type`, `size_bytes`, `resource_id`, `created_by`, `created_at`, `finished_at` |
| `job.finished` | A job ends as `done` or `failed`, including one failed at startup after a restart. | The same fields. |
| `job.saved` | The web app recorded the brands file the result was saved as. | The same fields. |
| `job.deleted` | A job is deleted, or its brand is. | The same fields, as they were. |

The prompt is never sent. Events are written to an `outbox_events` table in the same transaction as the change and relayed to Kafka, so they are delivered at least once; a consumer should ignore an event ID it has already handled.

### Consumed

The service reads `brands.brands` from the first offset as the consumer group `ai`, keeping a copy of each brand's name, short description and colors in `brands` and of every membership in `brand_members`. A brand created or a collaborator added a moment ago may not be in it yet; their requests get `404` until the event arrives.

| Type | What the service does |
| --- | --- |
| `brand.created` | Stores the brand and adds the owner as a member with the role `owner`. |
| `brand.updated` | Stores the brand's new name, description and colors. |
| `brand.collaborator_added`, `brand.collaborator_updated` | Stores the member with their role. |
| `brand.collaborator_removed` | Removes the member. |
| `brand.resource_removed` | Clears the file from a job whose result was saved as it. |
| `brand.deleted` | Removes the brand, its members and its jobs, emitting `job.deleted` for each. |

The group records the event IDs it handled in `processed_events` in the same transaction as its change, and an ID already recorded is skipped. The offset is committed only after that transaction, so a crash repeats an event instead of losing it. An event that fails is retried with backoff; one that can never apply is logged and skipped. Other brand events are ignored.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `DATABASE_URL` | required | PostgreSQL connection URL. |
| `JWT_SECRET` | required | The auth service's signing secret, at least 32 characters. |
| `KAFKA_BROKERS` | `localhost:29092` | Comma-separated broker addresses. |
| `PORT` | `8087` | HTTP port. |
| `RESULT_DIR` | required | Directory of the generated files. Docker Compose mounts the `ai-results` volume there. |
| `IMAGE_PROVIDER`, `VIDEO_PROVIDER`, `VOICE_PROVIDER`, `SUBTITLE_PROVIDER` | empty | The provider of each kind: empty for not configured, or `openai`. Any other value stops the service at startup. |
| `OPENAI_API_KEY` | empty | Required when any kind uses `openai`. |
| `OPENAI_BASE_URL` | `https://api.openai.com/v1` | Where the OpenAI API is. |
| `OPENAI_IMAGE_MODEL`, `OPENAI_VIDEO_MODEL`, `OPENAI_VOICE_MODEL`, `OPENAI_SUBTITLE_MODEL` | `gpt-image-1`, `sora-2`, `gpt-4o-mini-tts`, `whisper-1` | The models used. |
| `FFMPEG_PATH` | `ffmpeg` | The FFmpeg program subtitle jobs use. When `SUBTITLE_PROVIDER` is set and it cannot be found, the service stops at startup. The Docker image includes FFmpeg; on the host, devbox provides it. |
| `AI_WORKERS` | `2` | How many jobs run at once, 1 to 16. |
| `JOB_TIMEOUT_MINUTES` | `20` | How long one job may take before it is stopped and fails. |

Docker Compose passes `IMAGE_PROVIDER`, `VIDEO_PROVIDER`, `VOICE_PROVIDER`, `SUBTITLE_PROVIDER` and `OPENAI_API_KEY` through from `.env`, and leaves them empty otherwise. `devbox run ai` runs the service on the host against the `ai-db` container (`localhost:5439`), with the results in `services/ai/.data` (or `RESULT_DIR`) and the handed-over files in its `sources` directory and the port from `AI_PORT` (default 8087); stop the `ai` container first, since two instances would share the job queue.

## Tests

`go test ./...` runs the unit tests: the configuration, the prompt with the brand added, the request rules of each kind, file names, the mapping of errors to responses, the result store, taking the sound out of a video, a sound file, a silent video and a text file with the real FFmpeg (skipped when `ffmpeg` is not on the `PATH`; devbox provides it), and the OpenAI provider against a local stand-in for the API (each endpoint, the video polling and progress, SRT and WebVTT with a prompt and a language, no speech, a recording too long, refusals, a wrong key, a spent quota, an unreachable API, a cancelled video). The tests of the brand copy (a redelivered event ID is ignored), access per role, jobs and their listing, the workers with a stand-in provider (a result, provider failures, a timeout, a job deleted while running, a restart), subtitle jobs (handing over the file per role and size, the sound sent to the provider, files without sound or unreadable, a job deleted while waiting, the hour's wait and the removal of handed-over files), saving, the cleanup and the cascade when a brand is deleted need PostgreSQL and are skipped unless `TEST_DATABASE_URL` is set. From the repository root:

```sh
devbox run test-db
```

Each test creates its own database next to the `ai` one (`ai_test_<random>`), applies the migrations and drops it at the end. Set `AI_TEST_DATABASE_URL` to point the script at another server.

## Migrations

Pending migrations run when the service starts. To add one, from this directory:

```sh
migrate create -ext sql -dir migrations -seq <name>
```

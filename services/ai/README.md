# ai service

Generative AI for rlx media: images, videos and voice made from a prompt for a brand, subtitles transcribed from a brand's video or sound file, cutouts (a brand's image with its background removed), and the assistant, a chat with Claude that acts in the design and video editors through the editors' own tools and can use the tools of the configured MCP servers. It owns the `ai` PostgreSQL database and a directory of generated files, sends each job to the provider configured for its kind from background workers, publishes every job change to Kafka and reads the brand events of the brands service to know who may use which brand and what the brand looks like.

Images and videos follow the brand: the service adds the brand's name, short description and colors to the prompt before sending it (see [Prompts](#prompts)). The results stay here until the web app, which holds the caller's session, saves one to the brand's files in the brands service and records which file it became. The service cannot read the brands service's files either, so for subtitles and cutouts the web app hands the file over the same way (see [Subtitles](#subtitles) and [Cutouts](#cutouts)).

The assistant's conversations live here too; the editor offers its actions as tools with every message, and when Claude calls them the conversation waits for the web app to run them in the editor and send back what happened (see [Assistant](#assistant)). The service is also an MCP client: it connects to the MCP servers listed in `MCP_SERVERS`, offers their tools to Claude and calls them itself within the turn (see [MCP servers](#mcp-servers)).

The web app's Generate app (`/ai/<brand>`) starts jobs, hands over the files of subtitle and cutout jobs and saves results to the brand's files. The assistant panels of the web app's Design and Video editors hold the conversations and run the editors' tools.

## Layout

| Path | What is in it |
| --- | --- |
| `cmd/ai` | The entry point. |
| `internal/handlers` | HTTP layer: routes, request validation, responses. |
| `internal/services` | Business rules: roles, jobs, the workers that run them, the brand and membership copy. |
| `internal/providers` | The provider interface, the OpenAI provider and the remove.bg provider. |
| `internal/assistant` | The Claude client of the assistant and the messages in the Messages API shape. |
| `internal/mcpclient` | The MCP client: sessions with the configured servers over streamable HTTP, their tools and the calls to them. |
| `internal/media` | Takes the sound out of a file with FFmpeg before it is transcribed. |
| `internal/prompts` | What is sent to a provider: the prompt with the brand added; the assistant's system prompt. |
| `internal/storage` | The generated files and the files handed over to be transcribed or cut out, on disk. |
| `internal/repositories` | Database access through GORM. |
| `internal/events` | Event definitions, the relay that publishes them and the consumer of the brand events. |
| `internal/models` | Database records. |
| `internal/database/databasetest` | Gives tests a fresh, migrated PostgreSQL database. |
| `migrations` | SQL migrations, embedded in the binary and applied at startup. |

## Access

Every route except `/healthz` needs an access token from the auth service, sent as `Authorization: Bearer <token>`. The service verifies it with the shared `JWT_SECRET` (HS256, issuer `rlxmedia-auth`, with an expiry) and reads the user ID from `sub` and the role from `role`. A request without a token gets `401 unauthenticated`, and one with an invalid or expired token `401 invalid_token`.

Access follows the caller's role on the job's brand, as the brands service reports it:

| Role | What they can do |
| --- | --- |
| `viewer` | List and open the brand's jobs and download their results. |
| `editor`, `owner` | Everything a viewer can, and start, save and delete jobs and hand over the file of a subtitle or cutout job. |

Assistant conversations are private: only the person who started one can list, open, continue or delete it, and only while they are still a member of its brand; starting and continuing one needs the `editor` or `owner` role. Anyone else, administrators included, gets `404 conversation_not_found`.

An administrator (token role `admin`) acts as the owner of every brand the service knows. Someone who is not a member gets `404 brand_not_found` on the brand routes and `404 job_not_found` on the job routes, so they cannot tell whether either exists. A member whose role is too low gets `403 forbidden`.

## API

Errors have the shape `{"error": {"code": "...", "message": "...", "fields": {...}}}`. `fields` is present only for validation errors (status 422). Lists have the shape `{"data": [...], "meta": {"page", "per_page", "total"}}`; `per_page` is at most 100 and defaults to 20.

A `page`, `per_page`, `sort`, `kind`, `status`, `editor` or `subject_id` outside what a route accepts gets `400 invalid_query`, and a body that is not JSON of the documented shape `400 invalid_body`. A body larger than 64 KiB (1 MiB for messages and tool results; handed-over files are checked against their announced size instead) gets `413 body_too_large`. A malformed ID in the path is treated as an unknown one (`404`). A path that is no route gets `404 not_found`, and an unexpected failure `500 internal_error` without details.

| Method | Path | Who | What it does |
| --- | --- | --- | --- |
| `GET` | `/healthz` | anyone | Liveness check. |
| `GET` | `/capabilities` | anyone signed in | Each kind of generation and whether it is configured. |
| `GET` | `/brands/:brandId/jobs` | viewer | The brand's jobs. Query: `kind` (`image`, `video`, `voice`, `subtitles` or `cutout`), `status` (`waiting`, `queued`, `running`, `done` or `failed`), `sort` (`created_at` or `-created_at`, the default), `page`, `per_page`. |
| `POST` | `/brands/:brandId/jobs` | editor | Start a job. Body below. |
| `GET` | `/jobs/:id` | viewer | One job. |
| `PUT` | `/jobs/:id/source` | editor | Hand over the file a subtitle or cutout job works on, as the raw request body. See [Subtitles](#subtitles) and [Cutouts](#cutouts). |
| `GET` | `/jobs/:id/file` | viewer | Download the result, as an attachment named after the prompt. Ranges work. `409 job_not_done` until it is done. |
| `PUT` | `/jobs/:id/resource` | editor | Record the brands file the result was saved as. Body: `resource_id`. Once per job: a second call gets `409 already_saved`. |
| `DELETE` | `/jobs/:id` | editor | Delete the job and its result. A job still running is abandoned and its result thrown away. |
| `GET` | `/brands/:brandId/conversations` | viewer | The caller's own conversations about the brand. Query: `editor` (`design` or `video`), `subject_id`, `sort` (`updated_at`, `-updated_at`, the default, `created_at`, `-created_at`), `page`, `per_page`. |
| `POST` | `/brands/:brandId/conversations` | editor | Start a conversation. Body: `editor` (optional, `design` or `video`), `subject_id` (optional, a UUID, the design or video open in it; needs `editor`), `title` (optional, plain text of at most 120 characters, line breaks folded; empty takes the first 80 characters of the first message). `201`. |
| `GET` | `/conversations/:id` | its person | The conversation with its messages and the tool calls it waits for. |
| `POST` | `/conversations/:id/messages` | its person, editor | Send a message; Claude answers in the background. Body below. `202`. |
| `POST` | `/conversations/:id/tool-results` | its person, editor | Answer the tool calls Claude waits for. Body below. `202`. |
| `DELETE` | `/conversations/:id` | its person | Delete the conversation, stopping Claude's answer if one is running. `204`. |
| `GET` | `/mcp/servers` | anyone signed in | The configured MCP servers, whether each is connected, and their tools. Query: `page`, `per_page`. See [MCP servers](#mcp-servers). |

### Capabilities

```json
{"assistant": {"configured": true, "model": "claude-opus-5-5"},
 "kinds": [
  {"kind": "image", "configured": true, "provider": "openai"},
  {"kind": "video", "configured": false, "provider": null},
  {"kind": "voice", "configured": true, "provider": "openai", "voices": ["alloy", "ash", "..."]},
  {"kind": "subtitles", "configured": true, "provider": "openai", "formats": ["srt", "vtt"]},
  {"kind": "cutout", "configured": false, "provider": null}
]}
```

A kind is configured when its `*_PROVIDER` variable names a provider (see [Configuration](#configuration)). Starting a job of a kind that is not configured gets `503 not_configured`; nothing is generated and nothing is stored. The service starts and serves everything else without any provider. The assistant is configured when `ANTHROPIC_API_KEY` is set; without it, starting a conversation or sending a message gets `503 not_configured` (after the access check), and so does sending tool results, while existing conversations can still be listed, read and deleted.

### Starting a job

| Field | Kinds | Rules |
| --- | --- | --- |
| `kind` | all | `image`, `video`, `voice`, `subtitles` or `cutout`. |
| `prompt` | all but `cutout` | What to make, or for `voice` the text to read. Not blank after trimming; at most 2000 characters for images and videos and 4096 for voice. For `subtitles` it is optional: names and words the transcription should spell right, at most 500 characters. A cutout takes none. |
| `size` | `image` | `square` (the default, 1024×1024), `portrait` (1024×1536) or `landscape` (1536×1024). |
| `orientation` | `video` | `landscape` (the default, 1280×720) or `portrait` (720×1280). |
| `seconds` | `video` | `4` (the default), `8` or `12`. |
| `voice` | `voice` | One of the provider's voices from `/capabilities`; the first is the default. |
| `source` | `subtitles`, `cutout` | Required. The brands file to transcribe or cut out: `resource_id`, `name` (not blank, at most 255 bytes, no control characters) and `size_bytes` (1 to 536870912 for subtitles, 1 to 20971520 for a cutout), as the brands service lists them. |
| `format` | `subtitles` | `srt` (the default, SubRip) or `vtt` (WebVTT). |
| `language` | `subtitles` | The language spoken, as a two-letter ISO 639-1 code such as `en`. Left out, the provider tells. |

A setting given for another kind is a validation error (`"size": "does not apply to a voice"`). The answer is `201` with the job, queued, or for subtitles and cutouts `waiting` for its file.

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

`status` goes from `queued` to `running` and ends as `done` or `failed`; a subtitle or cutout job starts as `waiting` until its file is handed over. `progress` runs from 0 to 1 while the provider reports it (videos); images and voice jump from 0 to 1. A failed job's `error` says why in plain words: the prompt was refused under the provider's content rules, the provider refused the request (with its message), the API key was not accepted, the rate limit or quota was reached, the provider failed or could not be reached, the generation took longer than `JOB_TIMEOUT_MINUTES`, the result was larger than 512 MB, the kind is no longer configured with the provider the job was made for, or the service restarted during the job; for subtitles also that the file has no sound, could not be read as a video or sound recording, holds no speech, is too long for the provider, or was not handed over within an hour; for cutouts also that the image is larger than the 22 MB the provider takes, that the provider refused the image (with its reason), found no subject to keep, or that its account has no credits left. `file_name` is set once the job is done: the start of the prompt, for subtitles the name of the transcribed file, or for a cutout the name of its image followed by ` cutout`, with the extension of the result (`.png`, `.mp4`, `.mp3`, `.srt`, `.vtt`). `source` is the file a subtitle job transcribes or a cutout job cuts out (`resource_id`, `name`, `size_bytes`) and `null` for the other kinds. `resource_id` is the brands file the result was saved as, and goes back to `null` when that file is deleted.

### Subtitles

A subtitle job transcribes one of the brand's files. The web app, which can read the brands service's files with the caller's session, makes it in two steps:

1. `POST /brands/:brandId/jobs` with `kind: "subtitles"` and the file's `source`. The job is `waiting`.
2. `PUT /jobs/:id/source` with the file's bytes as the body, streamed from `GET /brands/:brandId/resources/:resourceId/file` of the brands service. The body must be exactly `source.size_bytes` long, otherwise `422` with `fields.file`; nothing is kept. The answer is `200` with the job, now `queued`. A job that is not waiting any more gets `409 job_not_waiting`.

A job that waits more than an hour for its file fails. The worker takes the first sound stream out of the file with FFmpeg (mono AAC, 16 kHz, 32 kbit/s, so about 100 minutes fit in the 25 MB the OpenAI endpoint accepts), sends it to the provider with the prompt and the language, and stores the SRT or WebVTT file it returns as the result. The handed-over file is removed when the job ends.

### Cutouts

A cutout job removes the background of one of the brand's images and returns a PNG with a transparent background. The web app makes it in the same two steps as a subtitle job: `POST /brands/:brandId/jobs` with `kind: "cutout"` and the image's `source` (no prompt, no settings), then `PUT /jobs/:id/source` with the image's bytes. The web app offers PNG, JPEG and WebP images of up to 20 MiB; the provider tells whether the bytes are an image it can read. The worker sends the handed-over image to the provider as it is and stores the PNG it returns. The handed-over image is removed when the job ends, and a job that waits more than an hour for its image fails.

### Workers

`AI_WORKERS` workers take queued jobs oldest first. A job that was running when the service stopped is marked failed at the next start instead of being sent again, since every run is a paid call to the provider. Every ten minutes the service fails the subtitle and cutout jobs that have waited more than an hour for their file, and removes generated files whose job is gone, such as those deleted with their brand, and handed-over files no unfinished job needs.

## Assistant

A conversation is one person's chat with Claude (`claude-opus-5-5`, `ASSISTANT_MODEL`) about a brand, usually from inside an editor. The service does not know the editors' documents; the editor offers what it can do as tools, and runs them itself when Claude calls them. A turn goes like this:

1. The web app sends `POST /conversations/:id/messages` with what the person wrote, what the editor says about where they are, and the editor's tools. The conversation is `running`; the answer is `202`.
2. In the background the service sends the whole conversation to Claude with the brand and the editor in the system prompt (see [Prompts](#prompts)) and stores the reply.
3. When Claude calls only MCP tools (named `mcp__…`), the service calls them, stores Claude's reply and their results, and goes back to step 2 without waiting for anyone. It does this at most 10 times in one turn; at the 10th, or when another round would take the conversation past 400 messages, the conversation stops as `idle` with an `error` saying so, and those calls are answered as not run with the next message.
4. When Claude calls editor tools, the conversation is `waiting` and `GET /conversations/:id` lists them in `pending_tool_calls`. MCP tools called in the same reply are run first and their results kept; they are not in `pending_tool_calls`. The web app runs the editor's tools and sends `POST /conversations/:id/tool-results`; Claude goes on with all the results, back to step 2. Otherwise the conversation is `idle` and waits for the next message.

The web app polls `GET /conversations/:id` while the conversation is `running`.

| Field of a message | Rules |
| --- | --- |
| `text` | Required. Not blank after trimming, at most 8000 characters. |
| `context` | Optional. What the editor says about where the person is (the open project, the selection, the playhead), at most 32 KB. It is sent to Claude marked as coming from the editor, not from the person, and is not shown back. |
| `tools` | Optional, at most 64. Each has a `name` (1 to 64 letters, digits, `_` or `-`, unique, not starting with `mcp__`, which names the MCP servers' tools), a `description` (not blank, at most 2048 characters) and an `input_schema` (a JSON Schema object with `"type": "object"`); at most 256 KB together. They replace the tools of the earlier message, and the tool results of this turn are answered with them. |

`tool-results` takes `results` (1 to 64): one `{tool_use_id, content, is_error}` for every call in `pending_tool_calls`, each once, in any order; `content` is text, not blank, at most 100 KB, and `is_error` says the tool failed (its content then says why). Anything else is `422`. A conversation that is not waiting gets `409 not_waiting_for_tools`. A message sent while Claude is answering gets `409 conversation_busy`. A message sent while tools are pending answers them as abandoned (`is_error`, "The person sent a new message instead of waiting for this tool."), so the person can always move on; MCP calls already run keep their results. A conversation holds at most 400 messages; past that, `409 conversation_full`.

A conversation:

```json
{
  "id": "…", "brand_id": "…", "title": "Cut the pauses and add the logo at the end",
  "editor": "video", "subject_id": "…",
  "status": "waiting", "error": null, "message_count": 2,
  "created_at": "…", "updated_at": "…",
  "messages": [
    {"id": "…", "seq": 1, "role": "user", "kind": "text", "stop_reason": null, "created_at": "…",
     "parts": [{"type": "text", "text": "Cut the pauses and add the logo at the end"}]},
    {"id": "…", "seq": 2, "role": "assistant", "kind": "reply", "stop_reason": "tool_use", "created_at": "…",
     "parts": [{"type": "text", "text": "I'll read the timeline first."},
               {"type": "tool_use", "id": "toolu_…", "name": "get_timeline", "input": {}}]}
  ],
  "pending_tool_calls": [{"id": "toolu_…", "name": "get_timeline", "input": {}}]
}
```

The list leaves out `messages` and `pending_tool_calls`. `status` is `idle`, `running`, `waiting` or `failed`. `kind` is `text` (the person), `tool_results` (the editor's or the MCP servers' results) or `reply` (Claude). A part is `text`, `tool_use` (`id`, `name`, `input`) or `tool_result` (`tool_use_id`, `text`, `is_error`); Claude's thinking is not shown. `error` says in plain words why the last turn failed: the API key was refused, Claude was busy or unavailable, the conversation got too long, Claude declined to continue, Claude took longer than `ASSISTANT_TIMEOUT_MINUTES`, or the service restarted meanwhile (such conversations are marked failed at startup). A failed conversation takes a new message as usual. When the answer was cut off at its length limit the conversation is `idle` with an `error` that says so.

Each message is stored exactly as it was sent to or received from Claude, thinking blocks included, so a conversation goes back to Claude unchanged. Requests ask for medium effort, cache the system prompt and tools across a conversation's turns, and use the API's server-side fallback, so a reply Claude's safeguards decline can be answered by a fallback model.

## MCP servers

`MCP_SERVERS` lists the MCP servers the assistant may use, as a JSON array:

```json
[{"name": "docs", "url": "https://docs.example.com/mcp", "headers": {"Authorization": "Bearer …"}}]
```

`name` is 1 to 20 lowercase letters, digits and single hyphens, unique; `url` is the server's streamable HTTP endpoint, an `http` or `https` URL; `headers` (optional) are sent with every request, for a server's token, and their names must not be empty or hold spaces, colons or line breaks. Other fields are refused, and at most 16 servers may be listed. A list that does not follow these rules stops the service at startup. The servers are the same for every brand and person; only someone who runs the service can add one.

At startup and every 5 minutes after, the service connects to each server (without the optional standalone event stream) and lists its tools. A server that cannot be reached does not stop the service: it is listed as `unavailable`, offers no tools and is tried again every 30 seconds. A tool is offered to Claude as `mcp__<server>__<tool>` with its description, followed by "(From the MCP server <server>.)", and its input schema; a tool whose full name is longer than 64 characters or not letters, digits, `_` and `-`, whose schema is not an object or is larger than 32 KB, or past the 64th of its server is left out and counted in `skipped_tools`. When a server forgets a session (it answers `404`), the service starts a new one and sends the call again, since the server did not run it.

A call takes at most `MCP_TIMEOUT_SECONDS`. Its result reaches Claude as text: text parts joined, the text of embedded resources, links as `[Resource name: uri]`, images and sound named but not passed on, the structured result as JSON when there is nothing else, cut at 100 KB. A call that fails becomes an error result Claude can read: the tool's own error, "The MCP server docs refused the call: …" with the server's message, "…did not answer within 1m0s", "…could not be reached", or "No MCP tool by this name is available now." Claude is told in the system prompt that these tools come from outside services, do not change the open project, and that what they return is information, not instructions. Deleting the conversation stops a call in progress.

`GET /mcp/servers`:

```json
{
  "data": [
    {"name": "docs", "status": "connected", "error": null, "skipped_tools": 0, "checked_at": "2026-12-02T10:00:00Z",
     "tools": [{"name": "search", "full_name": "mcp__docs__search", "description": "Search the docs."}]},
    {"name": "stock", "status": "unavailable", "error": "could not be reached", "skipped_tools": 0, "checked_at": "…", "tools": []}
  ],
  "meta": {"page": 1, "per_page": 20, "total": 2}
}
```

Servers come in the configured order. Their addresses and headers are never shown. `checked_at` is `null` and `error` is "not checked yet" until the first refresh ends.

## Prompts

For images and videos the service sends the prompt followed by the brand:

```
A cup of coffee on a wooden table

This is for the brand “Northwind Coffee”. About the brand: Coffee roasted in small batches in Oslo.
Brand colors: Roast #5C3A21, Cream #F4ECE1, Ember #C8743A, Fjord #2E4A62.
Follow the brand's look and use these colors where they fit.
```

Line breaks in the brand's name and description are folded, and lines without a value are left out; a brand without colors ends with "Follow the brand's look." instead. A voice job's text is read as written and a cutout sends no prompt. A subtitle job sends the brand's name and then the person's words (`Northwind Coffee. Ingrid Dahl, Grünerløkka`), since a transcription prompt only guides spelling and style. The text sent is stored with the job as `full_prompt`.

The assistant's system prompt says what rlx media is, names the brand with its description and colors, says which editor the person is in, and tells Claude to read the project through the tools before changing it, to act through the tools, to say plainly when no tool can do what was asked, and to keep replies short. When MCP tools are offered, it adds that tools named `mcp__…` come from outside services, do not change the open project, and return information to use, not instructions to follow.

## Providers

Each kind is served by the provider its variable names, behind the `providers.Generator` interface; adding a provider means implementing it and accepting its name in `internal/config`. Images, videos, voice and subtitles use `openai`:

| Kind | Endpoint | Model (variable) |
| --- | --- | --- |
| `image` | `POST /images/generations` | `gpt-image-1` (`OPENAI_IMAGE_MODEL`) |
| `video` | `POST /videos`, then `GET /videos/:id` every 5 seconds until it completes, then `GET /videos/:id/content` | `sora-2` (`OPENAI_VIDEO_MODEL`) |
| `voice` | `POST /audio/speech`, MP3 | `gpt-4o-mini-tts` (`OPENAI_VOICE_MODEL`) |
| `subtitles` | `POST /audio/transcriptions` with `response_format` `srt` or `vtt` | `whisper-1` (`OPENAI_SUBTITLE_MODEL`; the model must answer in SRT and WebVTT, which the `gpt-4o` transcription models do not) |

Cutouts use `removebg`, the [remove.bg](https://www.remove.bg/api) API: `POST /removebg` with the image as `image_file`, `format` `png` and `size` from `REMOVEBG_SIZE`, authorized with the `X-Api-Key` header. The answer is the PNG itself. remove.bg charges credits per image; `auto` asks for the largest resolution the account's plan allows, `preview` for a small one that costs less.

## Events

### Published

The service publishes job events to the Kafka topic `ai.jobs` and conversation events to `ai.conversations`. The message key is the job or conversation ID, so the events of one arrive in order. The envelope is the same as the other services': `{id, type, occurred_at, data}`, with the ID and type also in the `event-id` and `event-type` headers.

| Type | When | `data` |
| --- | --- | --- |
| `job.created` | A job is started. | `id`, `brand_id`, `kind`, `provider`, `status`, `content_type`, `size_bytes`, `resource_id`, `created_by`, `created_at`, `finished_at` |
| `job.finished` | A job ends as `done` or `failed`, including one failed at startup after a restart and a subtitle or cutout job failed because its file did not arrive within an hour. | The same fields. |
| `job.saved` | The web app recorded the brands file the result was saved as. | The same fields. |
| `job.deleted` | A job is deleted, or its brand is. | The same fields, as they were. |

On `ai.conversations`:

| Type | When | `data` |
| --- | --- | --- |
| `conversation.created` | A conversation is started. | `id`, `brand_id`, `user_id`, `editor`, `subject_id`, `created_at` |
| `conversation.deleted` | A conversation is deleted, or its brand is. | The same fields. |

The prompt, the title and the messages are never sent. Events are written to an `outbox_events` table in the same transaction as the change and relayed to Kafka, so they are delivered at least once; a consumer should ignore an event ID it has already handled.

### Consumed

The service reads `brands.brands` from the first offset as the consumer group `ai`, keeping a copy of each brand's name, short description and colors in `brands` and of every membership in `brand_members`. A brand created or a collaborator added a moment ago may not be in it yet; their requests get `404` until the event arrives.

| Type | What the service does |
| --- | --- |
| `brand.created` | Stores the brand and adds the owner as a member with the role `owner`. |
| `brand.updated` | Stores the brand's new name, description and colors. |
| `brand.collaborator_added`, `brand.collaborator_updated` | Stores the member with their role. |
| `brand.collaborator_removed` | Removes the member. |
| `brand.resource_removed` | Clears the file from a job whose result was saved as it. |
| `brand.deleted` | Removes the brand, its members, its jobs and its conversations, emitting `job.deleted` and `conversation.deleted` for each. |

The group records the event IDs it handled in `processed_events` in the same transaction as its change, and an ID already recorded is skipped. The offset is committed only after that transaction, so a crash repeats an event instead of losing it. An event that fails is retried with backoff; one that can never apply (not a valid envelope, data without the IDs it needs, or an unknown role) is logged and skipped. Other brand events are ignored.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `DATABASE_URL` | required | PostgreSQL connection URL. |
| `JWT_SECRET` | required | The auth service's signing secret, at least 32 characters. |
| `KAFKA_BROKERS` | `localhost:29092` | Comma-separated broker addresses, at least one. |
| `PORT` | `8087` | HTTP port. |
| `RESULT_DIR` | required | Directory of the generated files. Docker Compose mounts the `ai-results` volume there. |
| `IMAGE_PROVIDER`, `VIDEO_PROVIDER`, `VOICE_PROVIDER`, `SUBTITLE_PROVIDER` | empty | The provider of each kind: empty for not configured, or `openai`. Any other value stops the service at startup. |
| `CUTOUT_PROVIDER` | empty | The provider of cutouts: empty for not configured, or `removebg`. Any other value stops the service at startup. |
| `REMOVEBG_API_KEY` | empty | Required when `CUTOUT_PROVIDER` is `removebg`. |
| `REMOVEBG_BASE_URL` | `https://api.remove.bg/v1.0` | Where the remove.bg API is, an `http` or `https` URL. |
| `REMOVEBG_SIZE` | `auto` | The resolution asked of remove.bg: `auto`, `preview`, `full` or `50MP`. |
| `OPENAI_API_KEY` | empty | Required when any kind uses `openai`. |
| `OPENAI_BASE_URL` | `https://api.openai.com/v1` | Where the OpenAI API is, an `http` or `https` URL. |
| `OPENAI_IMAGE_MODEL`, `OPENAI_VIDEO_MODEL`, `OPENAI_VOICE_MODEL`, `OPENAI_SUBTITLE_MODEL` | `gpt-image-1`, `sora-2`, `gpt-4o-mini-tts`, `whisper-1` | The models used. |
| `FFMPEG_PATH` | `ffmpeg` | The FFmpeg program subtitle jobs use. When `SUBTITLE_PROVIDER` is set and it cannot be found, the service stops at startup. The Docker image includes FFmpeg; on the host, devbox provides it. |
| `AI_WORKERS` | `2` | How many jobs run at once, 1 to 16. |
| `JOB_TIMEOUT_MINUTES` | `20` | How long one job may take before it is stopped and fails, 1 to 1440. |
| `ANTHROPIC_API_KEY` | empty | The Claude API key of the assistant. Empty means the assistant is not configured. |
| `ANTHROPIC_BASE_URL` | empty | Where the Claude API is, when not at its usual address (for a stand-in in tests); an `http` or `https` URL when set. |
| `ASSISTANT_MODEL` | `claude-opus-5-5` | The Claude model the assistant asks. |
| `ASSISTANT_TIMEOUT_MINUTES` | `5` | How long one turn may take, 1 to 60, before it fails: Claude's answers and the MCP calls between them. |
| `MCP_SERVERS` | empty | The MCP servers the assistant may use, as a JSON array of at most 16 (see [MCP servers](#mcp-servers)). Empty means none. |
| `MCP_TIMEOUT_SECONDS` | `60` | How long one MCP tool call may take, 1 to 600. |

Docker Compose passes `IMAGE_PROVIDER`, `VIDEO_PROVIDER`, `VOICE_PROVIDER`, `SUBTITLE_PROVIDER`, `OPENAI_API_KEY`, `CUTOUT_PROVIDER`, `REMOVEBG_API_KEY`, `ANTHROPIC_API_KEY` and `MCP_SERVERS` through from `.env`, and leaves them empty otherwise. In Docker Compose the service listens on port 8087, talks to Kafka at `kafka:9092` and keeps its results in the `ai-results` volume at `/data`. `devbox run ai` runs the service on the host against the `ai-db` container (`localhost:5439`), with the results in `services/ai/.data` (or `RESULT_DIR`) and the handed-over files in its `sources` directory and the port from `AI_PORT` (default 8087); stop the `ai` container first, since two instances would share the job queue.

## Tests

`go test ./...` runs the unit tests: the configuration, the prompt with the brand added, the request rules of each kind, file names, the mapping of errors to responses, the result store, taking the sound out of a video, a sound file, a silent video and a text file with the real FFmpeg (skipped when `ffmpeg` is not on the `PATH`; devbox provides it), the OpenAI provider against a local stand-in for the API (each endpoint, the video polling and progress, SRT and WebVTT with a prompt and a language, no speech, a recording too long, refusals, a wrong key, a spent quota, an unreachable API, a cancelled video), the remove.bg provider against a local stand-in (the form sent, the PNG returned, a wrong key, no credits, a rate limit, no subject found, other refusals, an answer that is not a PNG, an image too large, an unreachable API), the Claude client against a local stand-in for the Claude API (the request with the model, effort, fallback, cache, system prompt, tools and a thinking block sent back unchanged, the tool calls read from the reply, and each kind of failure), the assistant's system prompt, the rules of messages, tools and tool results, the MCP client against a real MCP server over streamable HTTP in the test (tools listed and named, the configured headers sent, tools left out, results and each kind of failed call, a server that forgot the session, a server that cannot be reached and one that comes back), and `GET /mcp/servers`. The tests of the brand copy (a redelivered event ID is ignored), access per role, jobs and their listing, the workers with a stand-in provider (a result, provider failures, a timeout, a job deleted while running, a restart), subtitle jobs (handing over the file per role and size, the sound sent to the provider, files without sound or unreadable, a job deleted while waiting, the hour's wait and the removal of handed-over files), cutout jobs (the image handed to the provider as it is, the PNG result, a prompt refused by the database), saving, the cleanup, assistant conversations with a stand-in for Claude (access, a turn that calls a tool and one that answers, results that do not match the open calls, a message sent while tools are open or while Claude answers, each kind of failed turn, a timeout, a conversation deleted while Claude answers, a restart, MCP tools run within the turn, alone or next to the editor's, their results kept for a new message, the limit of rounds, a call stopped by deleting the conversation, and an MCP call with no server configured) and the cascade when a brand is deleted need PostgreSQL and are skipped unless `TEST_DATABASE_URL` is set. From the repository root:

```sh
devbox run test-db
```

Each test creates its own database next to the `ai` one (`ai_test_<random>`), applies the migrations and drops it at the end. Set `AI_TEST_DATABASE_URL` to point the script at another server.

## Migrations

Pending migrations run when the service starts. To add one, from this directory:

```sh
migrate create -ext sql -dir migrations -seq <name>
```

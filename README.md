# rlx media

One web app for everything a brand's content needs: a video editor, an illustration editor, generative AI and the brand's own assets, all in the same place.

> **Status:** early stage. Accounts and brands work: sign-in, registration, account settings, public profile pages with follows and follow requests, an admin area for accounts and roles, and brands with a logo, colors, a description, collaborators and a media library of files in folders and with tags, searchable and filterable by type, tag and author, backed by the auth and brands services. The Design app is a vector editor with shapes, the pen, text, the brand's images, layers, undo, autosave and PNG and SVG export. The landing page shows the gallery's categories, newest templates and most liked templates. The public gallery at `/gallery` lists templates published from designs, with search, filters by category, tag, brand and author, sorts, likes and copies into a brand; editors publish a design as a template from the Design app, edit its details, replace its content and unpublish it. `devbox run seed` fills the stack with sample accounts, brands, designs and templates. The video service stores video projects with their multi-track timelines (clips, texts, transitions, audio) and checks every save against the timeline rules and against the brand's files (a clip must use a video, sound or image of the brand and end within it), and lists the files the editor can use. Video and audio files uploaded to a brand are probed with FFprobe for their length and size, and videos get a thumbnail. The Video app lists a brand's videos and opens them in an editor with the tracks on a zoomable timeline, the brand's files to add as clips, dragging clips along and between tracks, trimming, cutting and joining them, adding, renaming, muting, hiding and removing tracks, texts with their size, position, colors, background and fades (dragged in the preview), clip volume, audio fades and fade, dissolve, wipe and slide transitions (drawn in the preview), clips whose file was deleted listed as missing, frame size and rate settings, a phone layout with touch panning, keyboard shortcuts, a preview that plays the timeline, undo and autosave. The editor exports the video to an MP4 file that the video service renders with FFmpeg as a background job; an exports page shows the progress, saves the finished file to the brand's files and offers the download. The AI service makes images, videos and voice from a prompt for a brand through the provider each kind is configured with (OpenAI so far), adds the brand's name, description and colors to image and video prompts, transcribes a brand's video or sound file into SRT or WebVTT subtitles once the web app hands the file over, removes the background of a brand's image into a transparent PNG (through remove.bg), and keeps the results for the web app to save to the brand's files; with no provider configured it says so. It also holds the assistant's conversations with Claude (`claude-opus-5-5`): the editor offers its actions as tools, and when Claude calls them the conversation waits for the editor to run them and send the results back. As an MCP client it connects to the MCP servers listed in `MCP_SERVERS` over streamable HTTP, offers their tools to Claude and calls them itself within the turn. Without `ANTHROPIC_API_KEY` the assistant says it is not configured. The Generate app on each brand has forms for images, video clips, voice, subtitles and cutouts of the brand's images, lists the brand's results with their progress, plays or shows them, and saves each finished one to the brand's files; a kind with no provider is shown as not configured. The Design and Video editors have an assistant panel: a chat with Claude that reads and changes the open project through the editor's own actions, each one undoable, and lists the MCP servers' tools. In the Design editor these are shapes, text, the brand's images, layer changes, order, background and selection; in the Video editor adding the brand's files as clips, texts and their style, clip volume, fades and transitions, moving, trimming, cutting, joining and deleting items, tracks, the selection and the playhead. Editors copy a design or a video at another preset size (posts, stories, banners and the other formats) with its layers or texts refitted to the new size. The designs and video services keep a version history of each design and video project and restore an earlier version (a video's restore checks its clips against the brand's files again). The Design and Video apps show a design's or video's history with a preview of each version (for a video, its frame and timeline), and editors restore one. Everything else described below is still planned.

## The idea

Whoever makes content for a brand usually works across four or five apps: one for video, one for graphics, one for AI, and a folder somewhere with the logos and colors. rlx media brings them together.

You save your brand once. After that you edit video and illustrations directly in the browser, and the generative AI already knows what the brand looks like and can work on it alongside you.

## Features

- **Video editor.** Multi-track timeline, cutting and joining clips, text, transitions, audio and export. The video service already stores each brand's projects and their timelines and refuses a timeline that breaks its rules, such as a clip that ends before it starts or two clips overlapping on one track; the rules are in the [video service README](services/video/README.md#the-timeline). Source clips and sound are uploaded to the brand's media library, which reads their length and size with FFprobe, refuses video and audio it cannot read, and draws a thumbnail of each video. The video service keeps a copy of those details from the brand events, so it refuses a clip that uses another brand's file or runs past the end of its source. In the web app, the Video app lists the brand's videos; its editor shows the tracks on a zoomable timeline with a playhead, adds the brand's videos, sound and images as clips, moves clips along and between tracks, trims, cuts and joins them, adds, renames, mutes, hides and removes tracks, adds and styles texts over the picture, sets each clip's volume, fades sound in and out, picks a transition for each video clip, lists clips whose file was deleted so they can be removed, changes the frame size and rate, works on a phone with touch, plays the timeline in a preview with its transitions and fades, undoes and autosaves. Export saves the video, hands the brand's files to the video service, which renders an MP4 with FFmpeg in the background, drawing the timeline the way the preview does, and the exports page shows the progress, saves the finished video to the brand's files and offers the download.
- **Illustration editor.** Canvas with layers, shapes, text and images, with PNG and SVG export.
- **Generative AI.** Images, clips, voice and subtitles generated from text, and backgrounds removed from the brand's images. The result lands directly in the brand and follows its look. The AI service already generates images, video clips and voice from a prompt through the provider configured for each kind (OpenAI's image, Sora and speech APIs so far), adds the brand's name, description and colors to image and video prompts, transcribes a brand's video or sound file into SRT or WebVTT subtitles (the sound taken out with FFmpeg and sent to OpenAI's transcription endpoint), removes the background of a brand's image through the remove.bg API, runs the jobs in the background with their status and progress, and keeps the results for the web app to save to the brand's files; a kind without a provider is reported as not configured and generates nothing. See the [AI service README](services/ai/README.md). In the web app, the Generate app (`/ai/<brand>`) has a form per kind, hands the file to transcribe or cut out from the brand's files to the AI service, shows the brand's results with their progress, previews images, videos and voice, saves each finished result to the brand's files and offers the download.
- **MCP connections.** The app connects to MCP servers, so the AI assistant can use external tools and act in the editor on its own, for example "cut the pauses and add the logo at the end". The AI service already runs the assistant's conversations with Claude, with the editor's actions offered as tools that the editor runs, and connects to the MCP servers configured in `MCP_SERVERS`, offering their tools to Claude and calling them within the turn; `GET /mcp/servers` lists them and their tools. The Design and Video editors have the assistant panel. The assistant cannot hear a video yet, so a request like "cut the pauses" needs the person to say where the pauses are.
- **Brands** (available). Each brand has a name, a logo, a color scheme, a short description, a long description written in a Notion-style editor, files of any kind, and collaborators invited by email as editors or viewers. The dashboard shows every brand you work on in a grid, with totals for all of them or for the one you select.
- **Media library** (available). Each brand's Files page: upload files into folders, rename and move files and folders, tag and untag files, and search the library by name with filters for type, tag and author and a choice of sort. Videos show a thumbnail, and videos, sound and images show their length and size. The rules are in the [brands service README](services/brands/README.md#the-media-library).
- **Templates and public gallery** (available). Editors publish a design from the Design app as a template with a title, a description, a category and tags, and later edit those details, replace the template's content with the design's current state, or unpublish it. Anyone can browse and search the templates at `/gallery` and filter them by category, tag, brand and author; members like them and copy them into their own brands as new designs. Images from the template's brand show as gray boxes, since a brand's files are open only to its people, and a copy into another brand keeps those boxes for the new brand's own images. The rules are in the [gallery service README](services/gallery/README.md) and the [web README](web/README.md#gallery).
- **Other tools.** Resizing for social network formats, background removal and version history. Resizing is available: the Design and Video apps copy a design or a video at another preset size, with the layers refitted to the new artboard or the texts to the new frame (see the [web README](web/README.md#copies-at-another-size)). Background removal is available as cutouts in the Generate app, through the remove.bg API when `CUTOUT_PROVIDER` is set (see the [AI service README](services/ai/README.md#cutouts)). Designs and video projects keep a version history: the designs and video services record each design's and video project's versions and restore one (see the [designs service README](services/designs/README.md#version-history) and the [video service README](services/video/README.md#version-history)), and the Design and Video apps list a design's or video's versions, preview one and restore it (see the [web README](web/README.md#version-history)).

## Users and access

| Role | What they can do |
| --- | --- |
| **Visitor** | Read-only access to the landing page, the public gallery and public profiles. |
| **Member** | Has an account and a profile (name, email, bio, picture). Creates, edits and deletes their own brands and files, and works on the brands they were invited to. |
| **Administrator** | Full rights over any resource. Manages users and roles on the Users page (`/dashboard/admin`), which only administrators see. |

Authentication uses JWT, and passwords are hashed with bcrypt. A Go middleware checks the token and the role on every route.

A profile is either public or private. Each member has a profile page at `/u/<id>` with their picture, name, bio and the people they follow and who follow them. Members can follow each other, and the details of a private profile are visible only after the follow request is accepted; the owner accepts or declines requests on their own profile page.

## Search and browsing

Templates, brands and files can be:

- **searched**,
- **filtered** by type, brand, tag and author,
- **sorted** by date, alphabetically or by popularity.

Lists are paginated. The landing page shows the newest and the most liked templates, plus the categories with their number of templates.

Forms are validated in both the frontend and the backend, with rules for each data type. A clip cannot end before it starts, and a color has to be a valid hex code.

`devbox run seed` fills a running stack with sample data; see [Sample data](#sample-data).

## Architecture

rlx media is split into services. Each backend service is a Go program with its own PostgreSQL database, and no service reads another one's database. Services tell each other what happened by publishing events to Apache Kafka.

| Part | Where | What it does |
| --- | --- | --- |
| **web** | `web/` | The Next.js app the user sees: landing page, sign-in, registration, the dashboard, brand pages, the Design app, the Video app, the Generate app, the gallery, profiles, account settings and the admin area. Built with stock shadcn/ui in its dark theme. |
| **auth** | `services/auth/` | Accounts, sign-in, roles and follows. Publishes account and follow events. See [its README](services/auth/README.md). |
| **designs** | `services/designs/` | Designs made in the Design app: the artboard size and the document. Keeps a copy of brand memberships from the brands events. See [its README](services/designs/README.md). |
| **brands** | `services/brands/` | Brands, their logos, colors, descriptions, collaborators and media library (files, folders and tags). Keeps a copy of the accounts from auth's events. See [its README](services/brands/README.md). |
| **gallery** | `services/gallery/` | Templates published from designs, their likes and copy counts. Keeps copies of accounts, brands, memberships and designs from the other services' events. See [its README](services/gallery/README.md). |
| **ai** | `services/ai/` | Generation jobs for images, videos, voice, subtitles of a brand's file and cutouts of a brand's image, sent to the configured provider by background workers, with the brand added to the prompt, and their results until they are saved to the brand. The assistant's conversations with Claude, with tools the editors offer and run and the tools of the configured MCP servers, which it calls itself. Keeps a copy of the brands and their memberships from the brands events. See [its README](services/ai/README.md). |
| **video** | `services/video/` | Video projects: the output size, the frame rate and the multi-track timeline, checked against the timeline rules and the brand's files on every save, the list of a brand's usable media, and exports rendered to MP4 with FFmpeg by background workers. Keeps a copy of brand memberships and of the brands' video, audio and image files from the brands events. Used by the web app's Video app. See [its README](services/video/README.md). |
| **Kafka** | `docker-compose.yml` | The event bus between services. Its log is kept on the `kafka-data` volume, so the topics survive a recreated container. |

Every new backend service goes in its own directory under `services/`, with its own database in `docker-compose.yml`.

The browser never talks to the services directly. The web server calls them and keeps the session tokens in http-only cookies. Logos and downloads also pass through the web server. It finds the services through `AUTH_SERVICE_URL`, `BRANDS_SERVICE_URL`, `DESIGNS_SERVICE_URL`, `GALLERY_SERVICE_URL`, `VIDEO_SERVICE_URL` and `AI_SERVICE_URL`, which default to `http://localhost:8081`, `:8082`, `:8083`, `:8084`, `:8086` and `:8087`.

## Getting started

You need [Docker](https://docs.docker.com/get-docker/) and [devbox](https://www.jetify.com/devbox). Devbox provides Go, Node.js and the `migrate` CLI at the versions the project uses.

Start everything in containers:

```sh
devbox run up
```

| URL | What |
| --- | --- |
| http://localhost:3000 | web |
| http://localhost:8081 | auth service |
| http://localhost:8082 | brands service |
| http://localhost:8083 | designs service |
| http://localhost:8084 | gallery service |
| http://localhost:8086 | video service |
| http://localhost:8087 | AI service |
| `localhost:29092` | Kafka, from the host |
| `localhost:5433` | auth database (user `auth`, password `auth`) |
| `localhost:5435` | brands database (user `brands`, password `brands`) |
| `localhost:5436` | designs database (user `designs`, password `designs`) |
| `localhost:5437` | gallery database (user `gallery`, password `gallery`) |
| `localhost:5438` | video database (user `video`, password `video`) |
| `localhost:5439` | AI database (user `ai`, password `ai`) |

An administrator is created on first start: `admin@rlxmedia.local` with the password `admin-password`. These and the other development defaults can be overridden in a `.env` file; see `.env.example`. Generation stays off until `.env` names a provider for a kind and its key, for example `IMAGE_PROVIDER=openai` and `OPENAI_API_KEY=...`, or `CUTOUT_PROVIDER=removebg` and `REMOVEBG_API_KEY=...` for background removal, and the assistant stays off until `.env` sets `ANTHROPIC_API_KEY`. `MCP_SERVERS` lists the MCP servers whose tools the assistant may use, as a JSON array (see the [AI service README](services/ai/README.md#mcp-servers)).

To work on one part, run only Kafka and the databases in Docker and the code on your machine:

```sh
devbox run infra   # Kafka and the databases
devbox run auth    # auth service on :8081
devbox run brands  # brands service on :8082
devbox run designs # designs service on :8083
devbox run gallery # gallery service on :8084
devbox run video   # video service on :8086
devbox run ai      # AI service on :8087
devbox run web     # Next.js dev server on :3000
```

Other scripts:

| Script | What it does |
| --- | --- |
| `devbox run test` | Vet and test the Go services and the seed program. Tests that need PostgreSQL are skipped. |
| `devbox run test-db` | Run every service's tests, including those against a real PostgreSQL. Starts the databases if they are not running; each test uses a throwaway database. |
| `devbox run seed` | Fill the running stack with sample data. |
| `devbox run lint` | Lint the web app. |
| `devbox run logs` | Follow the container logs. |
| `devbox run down` | Stop the containers. |

## Sample data

With the stack running, `devbox run seed` adds five sample members and four brands (Northwind Coffee, Lumen Cycling, Harbor Books and Fieldnote Studio), each with a logo, colors, a short and a long description, files, collaborators and designs. Six of the seven designs are published to the gallery as templates in four categories, and the sample members like some of them, so the landing page and `/gallery` have something to show. The program in `tools/seed` goes through the services' HTTP APIs like any other client, so every change emits its events and the brands, designs and gallery services fill their copies from Kafka.

| Email | Name | Profile |
| --- | --- | --- |
| `sara.lindqvist@example.com` | Sara Lindqvist | public, owns Northwind Coffee |
| `mihai.popescu@example.com` | Mihai Popescu | public, owns Lumen Cycling |
| `ioana.stan@example.com` | Ioana Stan | private, owns Harbor Books |
| `tom.becker@example.com` | Tom Becker | private, owns Fieldnote Studio |
| `elena.radu@example.com` | Elena Radu | public, editor or viewer on three brands |

They all sign in with the password `sample-password`, or the value of `SEED_PASSWORD` when it is set. Running the seed again signs in instead of registering and adds only what is missing: a brand, logo, text, collaborator, file, design or template that is already there is left as it is, so later edits are kept. Likes are added only when the seed publishes the template, so a like taken back stays gone; a template that was unpublished is published again. If one of these emails is already registered with another password, the seed stops and says so. The service addresses come from `AUTH_SERVICE_URL`, `BRANDS_SERVICE_URL`, `DESIGNS_SERVICE_URL` and `GALLERY_SERVICE_URL`.

## Tech stack

| Layer | Technology |
| --- | --- |
| **Backend** | Go services with Gin, each split into handlers, services and repositories. JSON responses with standard HTTP status codes. |
| **Messaging** | Apache Kafka between services. |
| **Data** | One PostgreSQL database per service, with GORM and golang-migrate migrations. Brand files are stored on a volume of the brands service for now; S3-compatible storage is planned. |
| **Frontend** | Next.js with TypeScript, Tailwind CSS, stock shadcn/ui and the BlockNote editor. The editors will run in the browser. |
| **Media** | FFprobe and FFmpeg in the brands service read uploaded video and audio and draw thumbnails. FFmpeg in the video service renders exports. |
| **AI** | External generation APIs behind a provider interface in the AI service (OpenAI so far). The assistant uses the Claude API (`claude-opus-5-5`) through the Anthropic Go SDK. The AI service is an MCP client (the official MCP Go SDK, streamable HTTP) that offers the configured MCP servers' tools to the assistant. |
| **Tooling** | Docker Compose and devbox (Go, Node.js, `migrate`, FFmpeg) for local development. Kubernetes manifests are planned and not written yet. |

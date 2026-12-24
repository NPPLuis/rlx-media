# rlx media

One web app for everything a brand's content needs: a video editor, an illustration editor, generative AI and the brand's own assets, all in the same place.

> **Status:** every feature described below works in the local stack: accounts with public and private profiles, follows and an admin area; brands with a logo, colors, descriptions, collaborators and a media library; the Design app (a vector editor with PNG and SVG export); the Video app (a multi-track timeline editor with MP4 export rendered by FFmpeg); the Generate app for images, video clips, voice, subtitles and background removal; an assistant panel in both editors backed by Claude (`claude-opus-5-5`) and the configured MCP servers; the public gallery of templates; copies at social media sizes; version history for designs and videos; and the Loyalty app (stamp cards for a brand's customers, in the browser, in Google Wallet and in Apple Wallet). Generation, the assistant and the two wallets stay off, and say so, until their providers and keys are set (see [Getting started](#getting-started)). The wallets were tested against stand-ins for Google and Apple, not yet with real accounts. Kubernetes manifests and S3-compatible file storage are not written yet.

## The idea

Whoever makes content for a brand usually works across four or five apps: one for video, one for graphics, one for AI, and a folder somewhere with the logos and colors. rlx media brings them together.

You save your brand once. After that you edit video and illustrations directly in the browser, and the generative AI already knows what the brand looks like and can work on it alongside you.

## Features

- **Video editor.** Multi-track timeline, cutting and joining clips, text, transitions, audio and export. The video service stores each brand's projects and their timelines and refuses a timeline that breaks its rules, such as a clip that ends before it starts or two clips overlapping on one track; the rules are in the [video service README](services/video/README.md#the-timeline). Source clips and sound are uploaded to the brand's media library, which reads their length and size with FFprobe, refuses video and audio it cannot read, and draws a thumbnail of each video. The video service keeps a copy of those details from the brand events, so it refuses a clip that uses another brand's file or runs past the end of its source. In the web app, the Video app lists the brand's videos; its editor shows the tracks on a zoomable timeline with a playhead, adds the brand's videos, sound and images as clips, moves clips along and between tracks, trims, cuts and joins them, adds, renames, mutes, hides and removes tracks, adds and styles texts over the picture, sets each clip's volume, fades sound in and out, picks a transition for each video clip, lists clips whose file was deleted so they can be removed, changes the frame size and rate, works on a phone with touch, plays the timeline in a preview with its transitions and fades, undoes and autosaves. Export saves the video, hands the brand's files to the video service, which renders an MP4 with FFmpeg in the background, drawing the timeline the way the preview does, and the exports page shows the progress, saves the finished video to the brand's files and offers the download.
- **Illustration editor.** Canvas with layers, shapes, text and images, with PNG and SVG export.
- **Generative AI.** Images, clips, voice and subtitles generated from text, and backgrounds removed from the brand's images. The results are saved to the brand's files and follow its look. The AI service generates images, video clips and voice from a prompt through the provider configured for each kind (OpenAI's image, Sora and speech APIs), adds the brand's name, description and colors to image and video prompts, transcribes a brand's video or sound file into SRT or WebVTT subtitles (the sound taken out with FFmpeg and sent to OpenAI's transcription endpoint), removes the background of a brand's image through the remove.bg API, runs the jobs in the background with their status and progress, and keeps the results for the web app to save to the brand's files; a kind without a provider is reported as not configured and generates nothing. See the [AI service README](services/ai/README.md). In the web app, the Generate app (`/ai/<brand>`) has a form per kind, hands the file to transcribe or cut out from the brand's files to the AI service, shows the brand's results with their progress, previews images, videos and voice, saves each finished result to the brand's files and offers the download.
- **MCP connections.** The app connects to MCP servers, so the AI assistant can use external tools and act in the editor on its own, for example "cut the pauses and add the logo at the end". The AI service runs the assistant's conversations with Claude, with the editor's actions offered as tools that the editor runs, and connects to the MCP servers configured in `MCP_SERVERS`, offering their tools to Claude and calling them within the turn; `GET /mcp/servers` lists them and their tools. The Design and Video editors have the assistant panel. The assistant cannot hear a video yet, so a request like "cut the pauses" needs the person to say where the pauses are.
- **Brands.** Each brand has a name, a logo, a color scheme, fonts uploaded as TTF, OTF, WOFF or WOFF2 files and used by the Design app, a short description, a long description written in a Notion-style editor, files of any kind, and collaborators invited by email as editors or viewers. The dashboard shows every brand you work on in a grid, with totals for all of them or for the one you select.
- **Media library.** Each brand's Files page: upload files into folders, rename and move files and folders, tag and untag files, and search the library by name with filters for type, tag and author and a choice of sort. Videos show a thumbnail, and videos, sound and images show their length and size. The rules are in the [brands service README](services/brands/README.md#the-media-library).
- **Templates and public gallery.** Editors publish a design from the Design app as a template with a title, a description, a category and tags, and later edit those details, replace the template's content with the design's current state, or unpublish it. Anyone can browse and search the templates at `/gallery` and filter them by category, tag, brand and author; members like them and copy them into their own brands as new designs. Images from the template's brand show as gray boxes, since a brand's files are open only to its people, and a copy into another brand keeps those boxes for the new brand's own images. The rules are in the [gallery service README](services/gallery/README.md) and the [web README](web/README.md#gallery).
- **Loyalty cards.** Each brand can have a stamp card in its own look: its colors, logo, stamps, background and texts, edited next to the card as customers get it on the web, in Google Wallet and in Apple Wallet. Customers scan a poster, enter a first name and have the card, without an app or an account. The brand's people scan the card with a phone, add stamps, give the rewards it earns and can undo the last thing for two minutes; phones of the team can do that without an rlx media account. A card changes on the customer's phone a moment later, also in the wallets. The rules are in the [loyalty service README](services/loyalty/README.md), and the pages in the [web README](web/README.md#loyalty-cards).
- **Other tools.** Resizing for social network formats, background removal and version history. Resizing is available: the Design and Video apps copy a design or a video at another preset size, with the layers refitted to the new artboard or the texts to the new frame (see the [web README](web/README.md#copies-at-another-size)). Background removal is available as cutouts in the Generate app, through the remove.bg API when `CUTOUT_PROVIDER` is set (see the [AI service README](services/ai/README.md#cutouts)). Designs and video projects keep a version history: the designs and video services record each design's and video project's versions and restore one (see the [designs service README](services/designs/README.md#version-history) and the [video service README](services/video/README.md#version-history)), and the Design and Video apps list a design's or video's versions, preview one and restore it (see the [web README](web/README.md#version-history)).

## Users and access

| Role | What they can do |
| --- | --- |
| **Visitor** | Read-only access to the landing page, the public gallery and public profiles. Takes a brand's loyalty card from its poster. |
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
| **web** | `web/` | The Next.js app the user sees: landing page, sign-in, registration, the dashboard, brand pages, the Design app, the Video app, the Generate app, the Loyalty app with the pages its customers open, the gallery, profiles, account settings and the admin area. Built with stock shadcn/ui in its dark theme. |
| **auth** | `services/auth/` | Accounts, sign-in, roles and follows. Publishes account and follow events. See [its README](services/auth/README.md). |
| **designs** | `services/designs/` | Designs made in the Design app: the artboard size and the document. Keeps a copy of brand memberships from the brands events. See [its README](services/designs/README.md). |
| **brands** | `services/brands/` | Brands, their logos, colors, descriptions, collaborators and media library (files, folders and tags). Keeps a copy of the accounts from auth's events. See [its README](services/brands/README.md). |
| **gallery** | `services/gallery/` | Templates published from designs, their likes and copy counts. Keeps copies of accounts, brands, memberships and designs from the other services' events. See [its README](services/gallery/README.md). |
| **ai** | `services/ai/` | Generation jobs for images, videos, voice, subtitles of a brand's file and cutouts of a brand's image, sent to the configured provider by background workers, with the brand added to the prompt, and their results until they are saved to the brand. The assistant's conversations with Claude, with tools the editors offer and run and the tools of the configured MCP servers, which it calls itself. Keeps a copy of the brands and their memberships from the brands events. See [its README](services/ai/README.md). |
| **video** | `services/video/` | Video projects: the output size, the frame rate and the multi-track timeline, checked against the timeline rules and the brand's files on every save, the list of a brand's usable media, and exports rendered to MP4 with FFmpeg by background workers. Keeps a copy of brand memberships and of the brands' video, audio and image files from the brands events. Used by the web app's Video app. See [its README](services/video/README.md). |
| **loyalty** | `services/loyalty/` | Loyalty programs and their cards: customers get a card without an account, members of the brand and phones of its team stamp it and give the rewards it earns. Draws the pictures of the cards and keeps the cards in Google Wallet and Apple Wallet up to date. Keeps a copy of the brands' names and memberships from the brands events. Used by the web app's Loyalty app. See [its README](services/loyalty/README.md). |
| **Kafka** | `docker-compose.yml` | The event bus between services. Its log is kept on the `kafka-data` volume, so the topics survive a recreated container. |

Every new backend service goes in its own directory under `services/`, with its own database in `docker-compose.yml`.

The browser never talks to the services directly. The web server calls them and keeps the session tokens in http-only cookies. Logos and downloads also pass through the web server. It finds the services through `AUTH_SERVICE_URL`, `BRANDS_SERVICE_URL`, `DESIGNS_SERVICE_URL`, `GALLERY_SERVICE_URL`, `VIDEO_SERVICE_URL`, `AI_SERVICE_URL` and `LOYALTY_SERVICE_URL`, which default to `http://localhost:8081`, `:8082`, `:8083`, `:8084`, `:8086`, `:8087` and `:8088`.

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
| http://localhost:8088 | loyalty service |
| `localhost:29092` | Kafka, from the host |
| `localhost:5433` | auth database (user `auth`, password `auth`) |
| `localhost:5435` | brands database (user `brands`, password `brands`) |
| `localhost:5436` | designs database (user `designs`, password `designs`) |
| `localhost:5437` | gallery database (user `gallery`, password `gallery`) |
| `localhost:5438` | video database (user `video`, password `video`) |
| `localhost:5439` | AI database (user `ai`, password `ai`) |
| `localhost:5440` | loyalty database (user `loyalty`, password `loyalty`) |

An administrator is created on first start: `admin@rlxmedia.local` with the password `admin-password`. These and the other development defaults can be overridden in a `.env` file; see `.env.example`. Generation stays off until `.env` names a provider for a kind and its key, for example `IMAGE_PROVIDER=openai` and `OPENAI_API_KEY=...`, or `CUTOUT_PROVIDER=removebg` and `REMOVEBG_API_KEY=...` for background removal, and the assistant stays off until `.env` sets `ANTHROPIC_API_KEY`. `MCP_SERVERS` lists the MCP servers whose tools the assistant may use, as a JSON array (see the [AI service README](services/ai/README.md#mcp-servers)). The loyalty cards work without any keys; the loyalty service README says what [Google Wallet](services/loyalty/README.md#google-wallet) and [Apple Wallet](services/loyalty/README.md#apple-wallet) need. To try the cards with real phones, `PUBLIC_URL` has to be an https address that they can open: browsers only give a page the camera over https.

To work on one part, run only Kafka and the databases in Docker and the code on your machine:

```sh
devbox run infra   # Kafka and the databases
devbox run auth    # auth service on :8081
devbox run brands  # brands service on :8082
devbox run designs # designs service on :8083
devbox run gallery # gallery service on :8084
devbox run video   # video service on :8086
devbox run ai      # AI service on :8087
devbox run loyalty # loyalty service on :8088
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

With the stack running, `devbox run seed` adds five sample members and four brands (Northwind Coffee, Lumen Cycling, Harbor Books and Fieldnote Studio), each with a logo, colors, a short and a long description, files, collaborators and designs. Six of the seven designs are published to the gallery as templates in four categories, and the sample members like some of them, so the landing page and `/gallery` have something to show. Northwind Coffee has a loyalty card with six customers, two of them with a reward to use. The program in `tools/seed` goes through the services' HTTP APIs like any other client, so every change emits its events and the brands, designs, gallery and loyalty services fill their copies from Kafka.

| Email | Name | Profile |
| --- | --- | --- |
| `sara.lindqvist@example.com` | Sara Lindqvist | public, owns Northwind Coffee |
| `mihai.popescu@example.com` | Mihai Popescu | public, owns Lumen Cycling |
| `ioana.stan@example.com` | Ioana Stan | private, owns Harbor Books |
| `tom.becker@example.com` | Tom Becker | private, owns Fieldnote Studio |
| `elena.radu@example.com` | Elena Radu | public, editor or viewer on three brands |

They all sign in with the password `sample-password`, or the value of `SEED_PASSWORD` when it is set. Running the seed again signs in instead of registering and adds only what is missing: a brand, logo, text, collaborator, file, design, template or loyalty card that is already there is left as it is, so later edits are kept. Likes are added only when the seed publishes the template, so a like taken back stays gone, and the same goes for the customers of the loyalty card; a template that was unpublished is published again. If one of these emails is already registered with another password, the seed stops and says so. The service addresses come from `AUTH_SERVICE_URL`, `BRANDS_SERVICE_URL`, `DESIGNS_SERVICE_URL`, `GALLERY_SERVICE_URL` and `LOYALTY_SERVICE_URL`.

## Tech stack

| Layer | Technology |
| --- | --- |
| **Backend** | Go services with Gin, each split into handlers, services and repositories. JSON responses with standard HTTP status codes. |
| **Messaging** | Apache Kafka between services. |
| **Data** | One PostgreSQL database per service, with GORM and golang-migrate migrations. Brand files are stored on a volume of the brands service and the images of the loyalty cards on one of the loyalty service for now; S3-compatible storage is planned. |
| **Frontend** | Next.js with TypeScript, Tailwind CSS, stock shadcn/ui and the BlockNote editor. The Design and Video editors run in the browser. |
| **Media** | FFprobe and FFmpeg in the brands service read uploaded video and audio and draw thumbnails. FFmpeg in the video service renders exports. |
| **AI** | External generation APIs behind a provider interface in the AI service: OpenAI for images, video, voice and subtitles, remove.bg for background removal. The assistant uses the Claude API (`claude-opus-5-5`) through the Anthropic Go SDK. The AI service is an MCP client (the official MCP Go SDK, streamable HTTP) that offers the configured MCP servers' tools to the assistant. |
| **Tooling** | Docker Compose and devbox (Go, Node.js, `migrate`, FFmpeg) for local development. Kubernetes manifests are planned and not written yet. |

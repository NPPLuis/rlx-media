# rlx media

One web app for everything a brand's content needs: a video editor, an illustration editor, generative AI and the brand's own assets, all in the same place.

> **Status:** early stage. The web app is scaffolded and the first backend service, auth, is working. Everything else described below is still planned.

## The idea

Whoever makes content for a brand usually works across four or five apps: one for video, one for graphics, one for AI, and a folder somewhere with the logos and colors. rlx media brings them together.

You save your brand once. After that you edit video and illustrations directly in the browser, and the generative AI already knows what the brand looks like and can work inside the project alongside you.

## Features

- **Video editor.** Multi-track timeline, cutting and joining clips, text, transitions, audio and export.
- **Illustration editor.** Canvas with layers, shapes, text and images, with PNG and SVG export.
- **Generative AI.** Images, clips, voice and subtitles generated from text. The result lands directly in the project and follows the selected brand.
- **MCP connections.** The app connects to MCP servers, so the AI assistant can use external tools and act in the editor on its own, for example "cut the pauses and add the logo at the end".
- **Brands.** Each brand holds logos, colors, fonts and a tone of voice, reused in any project.
- **Media library.** Upload files and organize them with folders and tags.
- **Templates and public gallery.** Projects can be published as templates that others can view, like and copy.
- **Other tools.** Resizing for social network formats, background removal and version history.

## Users and access

| Role | What they can do |
| --- | --- |
| **Visitor** | Read-only access to the landing page, the public gallery and public profiles. |
| **Member** | Has an account and a profile (name, email, bio, picture). Creates, edits and deletes their own projects, brands and files. |
| **Administrator** | Full rights over any resource. Manages users and roles. |

Authentication uses JWT, and passwords are hashed with bcrypt. A Go middleware checks the token and the role on every route.

A profile is either public or private. Members can follow each other, and the details of a private profile are visible only after the follow request is accepted.

## Search and browsing

Projects, templates, brands and files can be:

- **searched**,
- **filtered** by type, brand, tag and author,
- **sorted** by date, alphabetically or by popularity.

Lists are paginated. The landing page shows the newest and the most liked templates, plus the main categories.

Forms are validated in both the frontend and the backend, with rules for each data type. A clip cannot end before it starts, and a color has to be a valid hex code.

The database ships with realistic seed data.

## Architecture

rlx media is split into services. Each backend service is a Go program with its own PostgreSQL database, and no service reads another one's database. Services tell each other what happened by publishing events to Apache Kafka.

| Part | Where | What it does |
| --- | --- | --- |
| **web** | `web/` | The Next.js app the user sees. |
| **auth** | `services/auth/` | Accounts, sign-in and roles. Publishes account events. See [its README](services/auth/README.md). |
| **Kafka** | `docker-compose.yml` | The event bus between services. |

Every new backend service goes in its own directory under `services/`, with its own database in `docker-compose.yml`.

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
| `localhost:29092` | Kafka, from the host |
| `localhost:5433` | auth database (user `auth`, password `auth`) |

An administrator is created on first start: `admin@rlxmedia.local` with the password `admin-password`. These and the other development defaults can be overridden in a `.env` file; see `.env.example`.

To work on one part, run only Kafka and the databases in Docker and the code on your machine:

```sh
devbox run infra   # Kafka and the databases
devbox run auth    # auth service on :8081
devbox run web     # Next.js dev server on :3000
```

Other scripts:

| Script | What it does |
| --- | --- |
| `devbox run test` | Vet and test the Go services. |
| `devbox run lint` | Lint the web app. |
| `devbox run logs` | Follow the container logs. |
| `devbox run down` | Stop the containers. |

## Tech stack

| Layer | Technology |
| --- | --- |
| **Backend** | Go services with Gin, each split into handlers, services and repositories. JSON responses with standard HTTP status codes. |
| **Messaging** | Apache Kafka between services. |
| **Data** | One PostgreSQL database per service, with GORM and golang-migrate migrations. Media files will live in S3-compatible storage. |
| **Frontend** | Next.js with TypeScript and Tailwind CSS. The editors run in the browser. |
| **Video export** | Rendered on the server with FFmpeg. |
| **AI** | External generation APIs, plus an MCP client in the backend that exposes the app's tools to the assistant. |
| **Tooling** | Docker Compose and devbox for local development. Kubernetes manifests are planned and not written yet. |

# rlx media

One web app for everything a brand's content needs: a video editor, an illustration editor, generative AI and the brand's own assets, all in the same place.

> **Status:** early stage. This README describes what the project is going to be; the code is not written yet.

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

## Tech stack

| Layer | Technology |
| --- | --- |
| **Backend** | Go with Gin, split into handlers, services and repositories. JSON responses with standard HTTP status codes. |
| **Data** | PostgreSQL with GORM, migrations with golang-migrate. Media files live in S3-compatible storage. |
| **Frontend** | React with TypeScript. The editors run in the browser. |
| **Video export** | Rendered on the server with FFmpeg. |
| **AI** | External generation APIs, plus an MCP client in the backend that exposes the app's tools to the assistant. |

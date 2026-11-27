# rlx media

One web app for a brand's content: a video editor, an illustration editor, generative AI and the brand's assets. `README.md` describes the product and how to run it. This file is the rulebook for agents working in the repository.

## Layout

| Path | What |
| --- | --- |
| `web/` | Next.js app (TypeScript, Tailwind CSS v4, App Router). |
| `services/<name>/` | One Go backend service per directory. `services/auth` is the reference for all others. |
| `docker-compose.yml` | Local stack: Kafka, one PostgreSQL per service, the services, web. |
| `devbox.json` | Toolchain (Go, Node.js, `migrate`) and the project scripts. |

Kubernetes is planned and not implemented. Do not add manifests unless asked.

## Commands

Run everything through devbox so the tool versions match.

| Command | What it does |
| --- | --- |
| `devbox run up` / `down` / `logs` | Whole stack in Docker. |
| `devbox run infra` | Only Kafka and the databases. |
| `devbox run auth` | Auth service on the host, port 8081. |
| `devbox run web` | Next.js dev server, port 3000. |
| `devbox run test` | `go vet` and `go test` for the services. |
| `devbox run lint` | ESLint for the web app. |

In `web/`, also run `npx tsc --noEmit` before calling a change done.

## Git

- Commit messages are one line, lowercase, past tense, plain words: `added the auth service`, `changed the landing page color scheme`. No conventional-commit prefixes.
- No commit body, no description and no `Co-Authored-By` or other attribution lines.
- One commit per logical change, in an order that keeps the history readable (scaffold, then feature, then docs).
- Commit only when asked. Never push unless asked.
- Never commit `.env` files, secrets, `node_modules`, `.next`, `.devbox` or editor swap files.

## Architecture rules

- Each backend service owns its own PostgreSQL database. A service never reads or writes another service's database.
- Services talk to each other through Apache Kafka events. Do not add direct service-to-service database access or shared tables.
- A new service gets its own directory under `services/`, its own database and service entries in `docker-compose.yml`, its own Dockerfile and README, and a devbox script.
- The web app reaches the backend over HTTP only.
- Access tokens are JWTs signed with HS256 and the shared `JWT_SECRET`. Other services verify the token themselves and read the user ID from `sub` and the role from `role`. Roles are `member` and `admin`; a request without a token is a visitor.

## Go services

Follow `services/auth`. Its README documents the API, the events and the configuration; keep a service's README in step with its code.

### Structure

```
cmd/<service>/main.go     wiring and graceful shutdown only
internal/config           environment variables, validated at startup
internal/database         connection and migrations
internal/models           database records
internal/repositories     the only package that touches GORM
internal/services         business rules
internal/handlers         Gin routes, validation, middleware, responses
internal/events           event definitions and the outbox relay
migrations/               SQL migrations, embedded in the binary
```

Dependencies point one way: handlers call services, services call repositories. Handlers never touch the database, and repositories hold no business rules.

### Rules

- **Stack:** Gin, GORM with PostgreSQL, golang-migrate, `log/slog` for logging. Do not introduce another framework, ORM or logger.
- **Schema:** every schema change is a new numbered pair of files in `migrations/` (`migrate create -ext sql -dir migrations -seq <name>`). Never use GORM AutoMigrate and never edit a migration that has been committed.
- **IDs and time:** primary keys are UUIDv7 generated in Go (`uuid.NewV7()`). Timestamps are UTC.
- **Transactions:** changes that belong together run inside `Store.Transaction`.
- **Events:** never publish to Kafka directly from a request. Write an outbox row in the same transaction as the change; the relay publishes it. Events use the envelope `{id, type, occurred_at, data}`, are keyed by the entity ID, and are delivered at least once, so consumers must ignore an event ID they have already handled.
- **Errors:** services return the sentinel errors from `internal/services/errors.go`. Repositories translate GORM errors into their own. Only `handlers/response.go` maps errors to HTTP statuses, and it never leaks an internal error message to the client.
- **Responses:** JSON with standard HTTP status codes. Errors have the shape `{"error": {"code", "message", "fields"}}`. Validation failures are 422 with a message per field. Lists are `{"data": [...], "meta": {"page", "per_page", "total"}}`.
- **Validation:** validate in the handler with `binding` tags, and again in the frontend. Each data type gets real rules (an email is an email, a color is a hex code, a clip cannot end before it starts).
- **Lists:** paginate every list and accept only whitelisted sort keys. Never pass user input into `ORDER BY`.
- **Auth:** protect routes with the `authenticate` and `requireRole` middleware. Passwords are hashed with bcrypt and never logged or returned. Refresh tokens are stored hashed.
- **Config:** read configuration only in `internal/config`, from environment variables, and fail at startup when a required one is missing. No hardcoded secrets outside the development defaults in `docker-compose.yml` and `devbox.json`.
- **Style:** code is `gofmt`-formatted and passes `go vet`. Exported names and packages have doc comments. Comments explain why, not what.
- **Tests:** add tests next to the code they cover (`_test.go`, table-driven where it fits). `devbox run test` must pass.

## Web app

- Read `web/AGENTS.md` first. This Next.js version differs from older ones; check the bundled docs in `web/node_modules/next/dist/docs/` before using an API from memory.
- TypeScript everywhere, no `any`. Import from `src` with the `@/` alias.
- Server components by default. Add `"use client"` only for state, effects or browser APIs, and keep that component small.
- Components live in `src/components/<area>/`. A component used by one page stays in that page's area.
- Styling is Tailwind utilities. Shared class strings and shared pieces go in the area's `ui.tsx`.
- The page must pass `npm run lint` and `npx tsc --noEmit`, and must work at phone width (390px) without horizontal scroll.
- Do not add a dependency for something a few lines of code can do. Ask before adding an animation, icon or UI library.

### Design rules

The look is dark, minimal and industrial, with a luxury feel that comes from restraint. These rules apply to every page.

- **Tokens only.** Colors, fonts and easing come from the `@theme` block in `web/src/app/globals.css` (`deep`, `page`, `card`, `raised`, `line`, `line-strong`, `fg`, `fg-2`, `fg-3`, `accent`). Do not hardcode a new color in a component. The only exception is the sample brand content inside the product preview and the poster.
- **Neutral surfaces.** Everything is the graphite ramp. Depth comes from surface steps and hairline borders, not from shadows or glows.
- **One accent.** The champagne `accent` marks very few things: a selection, the playhead, a step number. It is never a background for a section or a button.
- **Banned:** gradients between hues, gradient text, glows, colored shadows, glassmorphism, background dot grids or blobs, emoji as icons, pill badges, and looping or decorative animation.
- **Type.** Newsreader (`font-display`) for large headlines only. Instrument Sans for everything else. Weights 400 to 600. Sentence case everywhere; no uppercase tracked labels and no italics for emphasis. Use `tabular-nums` for figures.
- **Spacing.** Multiples of 4px. Content sits in a `max-w-[1200px]` column with `px-6 lg:px-8`.
- **Radius.** Buttons and inputs 8 to 10px, cards and panels 16px. Not everything is a pill.
- **Motion.** Transition only named properties (`transition-colors`, `transition-[background-color,transform]`) with `ease-soft`, 150ms for hover. No `transition-all`, no `hover:scale` on cards. At most one entrance animation per page, and `prefers-reduced-motion` must be respected.
- **Copy.** Plain words that say what the product does. No exclamation marks and no hype words. Headlines, labels and buttons end without a period.
- **Honesty.** Do not invent prices, customer counts, testimonials, team members or features. Sample data in previews must be plausible and consistent with itself.
- **Accessibility.** Visible keyboard focus, text contrast of at least 4.5 to 1, real `alt` text or `aria-hidden` on decoration.

## Working rules

- Verify before reporting. Run the tests, the linter and, for anything visible or network-facing, the thing itself. Say plainly what was and was not checked.
- Keep the README files accurate. When behavior, endpoints, events, configuration or commands change, update the matching README in the same piece of work.
- Do not create planning or analysis documents unless asked.
- Ask before destructive actions: dropping volumes or data, rewriting git history, deleting files you did not create.
- Do not weaken a security rule (token checks, password hashing, role checks, validation) to make something work.

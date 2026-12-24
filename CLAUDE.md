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
- Signed-in pages go in `src/app/(app)/(pages)/`, or in `src/app/(app)/(tasks)/` when a page fills the room and brings its own bar. The layout of `(app)` holds the navigation, so it stays in place between pages; a page never renders it.
- Components live in `src/components/<area>/`. A component used by one page stays in that page's area.
- Styling is Tailwind utilities on the tokens in `src/app/globals.css` and the components in `src/components/ui/`. Pieces shared across areas live in their own area (`src/components/shell/`, `src/components/site/`, `src/components/forms/`, `src/components/art/`, `src/components/editor/`).
- The page must pass `npm run lint`, `npx tsc --noEmit` and `npm test` (unit tests with `node --test`, next to the code as `*.test.ts`), and must work at phone width (390px) without horizontal scroll.
- Do not add a dependency for something a few lines of code can do. Ask before adding an animation, icon or UI library. Base UI, the BlockNote editor (`@blocknote/shadcn`) and, for the stamps on loyalty cards only, lucide are already in.

### Sessions and data

- The browser never calls a backend service and never holds a token. Server code calls the services through `src/lib/auth/api.ts` (`authRequest`) and `src/lib/brands/api.ts` (`brandsRequest`), both built on `src/lib/http.ts`. Files (logos, downloads) reach the browser through Route Handlers under `/dashboard` that attach the token on the server. The tokens live in http-only cookies written only by `src/lib/auth/session.ts` and `src/proxy.ts`.
- Signed-in pages get the account from `requireAccount()`, inside a `<Suspense>` boundary. Reading cookies outside one is a build error in this Next.js setup, so keep layouts static and push the session read into a component.
- `src/proxy.ts` is only an optimistic gate and the place where an expired access token is renewed. Authorization is always decided by the service. Add a new signed-in area to its `matcher`.
- Forms submit to Server Actions and show errors with `useActionState`. Validate in the action before calling the service, map the service's field errors onto the fields, and never send a password back to the browser.
- Do not show a control for something that does not exist yet. Unbuilt sections are plain text, not links or buttons.
- An `id` comes from `useId`, never from a word written by hand. Next.js keeps the page before the current one in the document, hidden, and a label or an SVG reference takes the first `id` that matches.
- An error page calls `retry`, which reads the data again. `reset` only draws the page again.

### Design rules

The app reads as a quiet, precise native product: light, spacious, with one accent. The interface is neutral, and the color on a page is the brand's. These rules apply to every page.

- **Tokens first.** Colors, type sizes, radii, shadows and timings are variables in `src/app/globals.css`. Components use them by name and hold no values of their own. Something that looks wrong is fixed in the token or in the shared component, not on one page. The components in `src/components/ui/` started as shadcn/ui on Base UI and are ours to change.
- **Themes.** Light and dark follow the system; there is no switch. Light is the reference and mostly white: white ground, `#f5f5f7` surfaces, text `#1d1d1f`. Dark has a black ground and `#1c1c1e` surfaces. Check every change in both.
- **Color.** Neutrals and one accent, a golden brown (`#96691f`, on black the lighter `#d0a85f`), for actions and selection only. Where the accent is text it is `text-link`, a shade that stays readable on every surface. Red is for what failed or destroys something. Any other color comes from a brand's content: its logo, colors, designs and cards.
- **Type.** The system font on Apple devices, and Inter, shipped with the app, on all others. Never ship San Francisco: its license does not allow it. Reading text is 17px, controls and lists 15px, nothing is below 13px. Titles are large, semibold and set tight. Weights 400 to 600. Sentence case everywhere; no uppercase labels and no italics for emphasis. Use `tabular-nums` for figures.
- **Icons.** One set in `src/components/icons.tsx`: Phosphor's regular weight, 20px, one thickness. Larger only where the icon stands on its own, as on an app's tile. Add a missing icon there. No SF Symbols, no Apple logo and no emoji. The stamps on loyalty cards are content that the loyalty service draws, so `stamp-icon.tsx` keeps the drawings of that service.
- **Shape.** Controls have a radius of 12px and surfaces 20px. What sits inside something rounded gets its radius minus the gap between them.
- **Surfaces.** Depth comes from the ground, the surfaces on it and a neutral shadow under what floats, not from borders. A surface holds rows that belong together, the navigation or a real object, such as a card or a poster. Headings and text stand on the ground. No surface inside another, and no page made of a grid of equal cards. Only the editors turn it around: the ground there is gray and the panels on it are white (`panel`).
- **Blur** is only for the top bar, the tab bar on phones and floating toolbars, where content passes under them.
- **Layout.** Signed-in pages have a sidebar on wide screens and a tab bar on phones, both in `src/components/shell/`, with the brand's apps one click away. Pages for visitors have the top bar. An editor has the work in the middle, its tools floating under it and its panels at the right. Text is left aligned; only the landing page centers its opening. Spacing in multiples of 4px.
- **Lists and settings** are rows on one surface, from `src/components/ui/list.tsx`: a row leads somewhere, is a field without a box of its own, or is an action. The title of a list stands above it and a note under it.
- **States.** A page has a placeholder in the shape of what comes, an empty state that says what goes there and offers the first step, and an error with a way on (`placeholders.tsx`, `not-available.tsx` and `page-error.tsx` in `src/components/shell/`, `ui/empty.tsx`). A button whose result shows in a dialog does not stand in the empty state, which goes away with the first item and takes the dialog with it.
- **Motion.** 200 to 350ms with the curves from `globals.css`, on named properties (no `transition-all`), to show what changed, and starting from what was pressed. Nothing loops and nothing grows on hover. `prefers-reduced-motion` must be respected.
- **Banned:** gradients, gradient text, glows, colored shadows, decorative blobs and patterns, emoji as icons, pill badges, cards in cards. Principles of other products are fine to learn from; their texts, pictures and pages are not to be copied.
- **Copy.** Plain words that say what the product does. No exclamation marks and no hype words. Headlines, labels and buttons end without a period.
- **Honesty.** Do not invent prices, customer counts, testimonials, team members or features. Sample data must be plausible and consistent with itself.
- **Accessibility.** Visible keyboard focus, one `h1` and one `main` on a page, a link inside a sentence underlined (`link`), text contrast of at least 4.5 to 1 in both themes, targets of 44px on phones, real `alt` text or `aria-hidden` on decoration.

## Working rules

- Verify before reporting. Run the tests, the linter and, for anything visible or network-facing, the thing itself. Say plainly what was and was not checked.
- Keep the README files accurate. When behavior, endpoints, events, configuration or commands change, update the matching README in the same piece of work.
- Do not create planning or analysis documents unless asked.
- Ask before destructive actions: dropping volumes or data, rewriting git history, deleting files you did not create.
- Do not weaken a security rule (token checks, password hashing, role checks, validation) to make something work.

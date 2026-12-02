# web

The Next.js app of rlx media: the landing page, sign-in and registration, the dashboard with every brand you work on, the brand pages, the Design app, the Video app, the public gallery, profiles, account settings and the admin area.

### Profiles

`/u/[id]` is a member's profile, open to visitors too: picture, name, bio, join date, follower and following counts, and the followers and following lists (`?list=following`, `?page=2`). The button next to the name follows, asks to follow a private profile, withdraws a pending request or unfollows; visitors get a link to sign in, and the owner a link to account settings. A private profile shows only the name, picture and counts until the viewer's request is accepted. On their own private profile the owner also sees the requests waiting on them (`?list=requests`) to accept or decline, and can remove followers. The account menu links to your own profile. The rules for what to show are in `src/lib/auth/profiles.ts`, with unit tests.

### Gallery

`/gallery` is the public gallery of templates, open to visitors, 24 per page. Search by title, description or tag (`?q=`), filter by category (`?category=post`, `story`, `banner`, `presentation`, `print`, `other`) and tag (`?tag=`), and sort by date, likes, copies or title (`?sort=`, the values the gallery service accepts). A template's page links to its brand's templates (`?brand=<id>`) and its author's (`?author=<account id>`); those two filters show above the grid with a button to remove them. `?type=design` is accepted too, though designs are the only type so far. All of it lives in the URL, and changing a filter starts again at page one. Every page header links to the gallery.

`/gallery/[id]` shows one template large, with its category, description, brand, author, date, size, likes, copies and tags. Members like it and copy it into a brand they own or edit, which creates a design from it in the designs service and opens it in the Design app; visitors get a link to sign in. Those who may change the template (its author, an owner or editor of its brand, an administrator) also edit its title, description, category and tags in a dialog, unpublish it, and get links to the design it came from and to that design's publishing page.

Publishing starts in the Design editor: the Export menu has a Gallery item, "Publish as a template", or "Manage the template" once the design is in the gallery. It saves any pending change first, then opens `/design/[brandId]/[designId]/publish`. That page shows the design as the gallery will show it and a form for the title (the design's name to start with), description, category (guessed from the artboard's shape) and tags, separated by commas; publishing opens the new template's gallery page. Once published, the same page shows the template with its likes and copies, edits its details, replaces its content with the design as it is saved now (a template is a snapshot, so later edits to the design stay out of the gallery until then), and unpublishes it. Viewers of the brand get a note that only owners and editors publish. The web server reads the saved design and sends its size and document to the gallery service, so what is published is always what the designs service holds. The form rules are in `src/lib/gallery/publishing.ts`, with unit tests.

The previews are drawn in the browser from the template's document with the Design app's own node renderer. A listing from the gallery service has no documents, so the web server reads each template on the page in parallel, and leaves out a document over 256 KB, which then shows as an empty artboard. Images placed from the template brand's files cannot be shown: a brand's files are open only to its people. They show as gray boxes of the same size and place, and the page says so. A copy into the template's own brand keeps the images; a copy into any other brand keeps the gray boxes instead, as rectangles to replace with that brand's images. The query rules and the document handling are in `src/lib/gallery/templates.ts`, with unit tests, and the Server Actions in `src/app/gallery/actions.ts`.

The landing page (`/`) shows the gallery under the sample brand: the six categories with their number of templates, each linking to `/gallery?category=…`, then the four newest templates and the four most liked, each row with a link to the full gallery in that order. The most liked row leaves out templates nobody liked and is hidden when there are none; with no templates at all the page says so. The landing page is the same for everyone, so it reads the gallery without a token, inside a `<Suspense>` boundary, and shows a short notice if the gallery service is down. The paths and the row rules are in `src/lib/gallery/landing.ts`, with unit tests.

### Admin area

`/dashboard/admin` lists every account for administrators, 25 per page: search by name or email (`?q=`), filter by role (`?role=member` or `admin`) and sort by join date, name or email (`?sort=`, the values the auth service accepts). Each row links to the profile and has a role menu and a delete button that asks first. An administrator's own row has neither; they change their own account from account settings. The service refuses to demote or delete the last administrator, and the page shows its message. The account menu shows the Users link only to administrators, and members get a 404 for the page; the auth service checks the role on every call anyway. The query rules are in `src/lib/auth/admin.ts`, with unit tests.

Each brand has its own pages under `/dashboard/brands/[id]`, sharing one navigation: Overview (logo, name, short description, figures, colors, then a grid of links to the other sections and to the apps), Description (the long description), Files, People and Settings.

Apps are listed in `src/lib/apps.ts`. The first one is Design: `/design/[brandId]` lists the brand's designs, and `/design/[brandId]/[designId]` opens the editor full screen, and `/design/[brandId]/[designId]/publish` puts the design in the gallery (see [Gallery](#gallery)).

### Files

`/dashboard/brands/[id]/files` is the brand's media library. It opens at the top of the library with its folders first, then its files, 20 files per page; a folder opens with `?folder=<id>` and breadcrumbs lead back up. Searching by file name (`?q=`) or filtering by type (`?type=image`, `video`, `audio`, `document`, `other`), tag (`?tag=`) or the person who added the file (`?author=<account id>`) covers the whole library and shows each file's folder; `?sort=` takes the file sorts the brands service accepts. All of it lives in the URL, and changing a filter starts again at page one. A file's tags link to that tag's filter. Under a file's name the page shows what the brands service found in it: the length of a video or sound, the size of a video or image, and "no sound" for a silent video. A video with a thumbnail shows it in place of the type icon, loaded through `/dashboard/brands/[id]/files/[resourceId]/thumbnail`.

Editors and owners upload into the folder they are in, create folders there, and use each row's menu to rename, move or delete a file and to add or remove its tags, or to rename, move or delete a folder. A folder can only be deleted once it is empty, and a folder cannot be moved into itself or a folder inside it. Viewers browse, search and download. The query rules, the folder tree and the name and tag checks are in `src/lib/brands/library.ts`, with unit tests, and the Server Actions in `src/app/dashboard/brands/library-actions.ts`.

### The Design editor

A vector editor drawn as SVG with no canvas library. The code is in `src/components/design/editor/`, and the document model and geometry are in `src/lib/design/scene.ts`, which has unit tests (`npm test`).

- **Tools:** select (V), hand (H or hold space), rectangle (R), ellipse (O), line (L), pen (P: click for corners, drag for curves, click the first point to close, Enter to finish), text (T), and images from the brand's files (I).
- **Editing:** move with snapping to the artboard and other layers (hold Alt to skip it), resize from eight handles (Shift keeps proportions), rotate from the top handle (Shift steps by 15°), align, nudge with the arrows, duplicate, copy, cut and paste, bring forward and back, undo and redo.
- **Layers:** rename, hide, lock and drag to reorder.
- **Properties:** position, size, rotation, opacity, fill and stroke from the brand's colors or any hex code, corner radius, and font, weight, size, line height and alignment for text.
- **Saving:** autosaves to the designs service a moment after each change. A save that lost a race with someone else's is refused and the editor asks for a reload, so nobody's work is silently overwritten. Viewers open designs read-only.
- **Export:** PNG at 1x or 2x and SVG, with images and the Geist font embedded. Export copies what the canvas draws, so the file matches the screen.
- **Gallery:** editors publish the design as a template from the same menu; see [Gallery](#gallery).

### The Video editor

`/video/[brandId]` lists the brand's videos with their length, frame size and last edit; editors create one with a name, a frame size (reel or story 1080 × 1920, square, portrait, Full HD, HD or a custom size with even sides from 16 to 4096) and a frame rate (24, 25, 30, 50 or 60), and delete them. `/video/[brandId]/[projectId]` opens the editor. The code is in `src/components/video/editor/`, and the timeline model is in `src/lib/video/timeline.ts`, with unit tests; it follows the video service's rules (see its [README](../services/video/README.md#the-timeline)), and the service checks every save again.

- **Files:** the side panel lists the brand's videos, sound and images that the video service knows (probed files only), with thumbnails and lengths. The plus button adds one at the playhead: a video on a video track with its sound, a sound or a video without a picture on an audio track, an image for three seconds. It goes on the selected item's track when there is room after the playhead, otherwise on a track of its kind that is free at the playhead, otherwise on a new track. Text tracks sit on top, then video, then sound.
- **Missing files:** a clip whose file was deleted from the brand shows as a missing file on the timeline and is left out of the preview. The side panel lists those clips by track and time above the files; selecting one selects the clip and moves the playhead to it, and "Remove" takes them all off the timeline in one undo step. The video service refuses a changed timeline that still uses a deleted file, so changes are not saved until they are removed (the save message says why).
- **Timeline:** one row per track, a ruler, and a playhead you move by pressing or dragging on the ruler or an empty spot, or with the arrow keys (a frame; with Shift a second). Click an item to select it; Delete or Backspace removes it. Undo and redo with ⌘Z and ⇧⌘Z; a whole drag is one step. The zoom buttons and `+`/`-` change the scale from 5 to 320 pixels per second and keep the playhead where it is on screen. The keyboard button lists every shortcut.
- **Editing:** drag a clip along its track or onto another track of the same kind; it snaps to the edges of other items and to the playhead within 8 pixels, and settles in the nearest gap it fits instead of overlapping. Alt with the arrows moves the selected clip by a frame (Shift: a second) or to the track of its kind above or below. Drag a clip's edges to trim it: trimming the start moves where it begins in its file, and neither edge goes past the file's start or end, a neighbour, or below a tenth of a second; a clip whose file is unknown can only get shorter. S or the scissors cut the selected clip at the playhead, or every clip under the playhead when nothing is selected; the second part goes on where the first stops in the file. J joins the selected clip with the clip it touches when both play the same file without a jump, so a cut can be joined back. Transitions and fades that no longer fit after a change are shortened or dropped, like the service requires.
- **Tracks:** "Track" adds a video or audio track. Each track's menu renames it, mutes it (video and audio tracks), hides it (video and text tracks; a hidden track is dimmed and not drawn in the preview) or removes it with everything on it.
- **Texts:** "Text" or T adds a text at the playhead for three seconds, in the middle of the frame and a twelfth of its height tall, on the selected text's track when there is room, otherwise on a free text track or a new one. Selecting a text replaces the files with its panel: the words (shown in the preview as you type and one undo step when the field loses focus; a blank text is not kept), size in pixels of the output frame, semibold, alignment, position across and down as a percentage of the frame (the text's centre), color and an optional background box from the brand's colors or any hex code, and fade in and fade out in seconds (together no longer than the text; a longer fade-in shortens the fade-out). Drag a text in the preview to move it; a drag is one undo step. Texts are moved, trimmed, cut and deleted on the timeline like clips. Lines break only where the words do.
- **Clips:** selecting a clip replaces the files with its panel. Videos and sound have a volume from 0 to 200 %. Clips on audio tracks fade in and out (in seconds, together no longer than the clip; a longer fade-in shortens the fade-out). Clips on video tracks pick how they come in: no transition, a fade over the tracks below (or from black on the lowest track), or a dissolve, wipe or slide from the last frame of the clip that ends exactly where this one starts. A transition lasts from 0.1 to 5 seconds, no longer than the clip and, for the three that come from the clip before, no longer than that clip either; the kinds that need a clip right before are switched off when there is none. The timeline marks how much of a clip its transition covers.
- **Preview:** the frame at the playhead, at the project's proportions. Texts are drawn with their fades. Transitions are drawn as they play: a fade or a dissolve raises the clip's opacity, a wipe uncovers it from left to right, and a slide pushes the clip before out to the left; during a dissolve, wipe or slide the clip before stays on its last frame, silent, underneath. Sound follows each clip's volume and fades. Every video track plays its current clip in a media element of its own that follows the editor's clock, and earlier tracks are drawn above later ones; pictures are fitted inside the frame. Audio tracks play under it, and muted tracks are silent. Space plays and pauses, Home goes back to the start. Browsers play at most at full volume, so the preview plays a clip set above 100 % at 100 %. Files are streamed with range requests, so a long clip starts at once and seeking does not download all of it.
- **Frame:** the side panel shows the frame size and rate; "Change" opens a dialog with the same formats, custom even sizes from 16 to 4096 and frame rates as a new video. Clips and texts keep their times and places (text positions are fractions of the frame, text sizes stay in pixels), and the preview takes the new proportions at once. The frame rate sets how far the arrow keys step.
- **Phones:** below the `lg` width the page scrolls: the preview stays at the top, the timeline follows and the panels come last. On a touch screen a finger pans the timeline sideways from an empty spot or from an item that is not selected; a tap on an empty spot moves the playhead, a tap on an item selects it, and a selected item is then dragged and trimmed with a finger (its trim handles are wider). Dragging on the ruler scrubs.
- **Saving:** autosaves the timeline, the name and the frame to the video service a moment after each change, sending the version it last saw; a save that lost a race asks for a reload, and a timeline the service refuses shows its first reason and is sent again after the next change. Viewers open projects read-only.

It is built from stock [shadcn/ui](https://ui.shadcn.com) components in the dark theme (`src/components/ui/`) and uses [BlockNote](https://www.blocknotejs.org) with its shadcn theme for brand descriptions. The rules for working on it are in the repository's `CLAUDE.md`.

## Running it

From the repository root:

```sh
devbox run infra    # Kafka and the databases
devbox run auth     # auth service on :8081
devbox run brands   # brands service on :8082
devbox run designs  # designs service on :8083
devbox run gallery  # gallery service on :8084
devbox run video    # video service on :8086
devbox run web      # this app on :3000
```

## Configuration

| Variable | Default | What |
| --- | --- | --- |
| `AUTH_SERVICE_URL` | `http://localhost:8081` | Where the auth service is. |
| `BRANDS_SERVICE_URL` | `http://localhost:8082` | Where the brands service is. |
| `DESIGNS_SERVICE_URL` | `http://localhost:8083` | Where the designs service is. |
| `GALLERY_SERVICE_URL` | `http://localhost:8084` | Where the gallery service is. |
| `VIDEO_SERVICE_URL` | `http://localhost:8086` | Where the video service is. |
| `SESSION_COOKIE_SECURE` | `true` in production | Set to `false` to serve the session cookies over plain http. |

## How it talks to the backend

The browser never calls a service and never sees a token. `src/proxy.ts` sends visitors from the signed-in area to the sign-in page and renews expired tokens there and on the profile and gallery pages, which visitors see too. The gallery is read with the member's token when there is one, so likes and edit rights show, and without it when the service no longer accepts it. Server Actions and server components call the services through `src/lib/http.ts`, and the tokens live in http-only cookies. Logos, file downloads and video thumbnails go through the Route Handlers under `src/app/dashboard/brands/[id]/`, which attach the token on the server and pass the file on with the service's safety headers. The file route also passes `Range`, `If-Range` and `If-Modified-Since` on and the answer's `206`, `304` or `416` back, so the video editor can stream and seek.

Uploads go through Server Actions, whose body limit (and the proxy's) is raised to 101 MB in `next.config.ts` for files of up to 100 MB. A video or audio file the brands service cannot read comes back as an error on the file field.

The Geist font ships with the app in `src/app/fonts/` (with its SIL Open Font License) and is loaded with `next/font/local`, so building the image does not need to reach Google Fonts.

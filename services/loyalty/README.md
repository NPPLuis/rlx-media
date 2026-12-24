# loyalty service

Loyalty cards for rlx media: a brand sets up one program, its customers get a card without making an account, and the brand's members stamp the card and give the rewards it earns. It owns the `loyalty` PostgreSQL database and reads the brand events of the brands service to know the brands and who may work on them. It publishes no events: no other service needs them yet.

What works now is the service itself: programs, cards, stamps, rewards, undoing, the look of a card with its images and pictures, the customers' own routes, [phones for the team](#team-phones), [Google Wallet](#google-wallet) and [Apple Wallet](#apple-wallet). Both wallets are off until they are given keys.

## Layout

| Path | What is in it |
| --- | --- |
| `cmd/loyalty` | The entry point. |
| `internal/handlers` | HTTP layer: routes, request validation, responses, request logs. |
| `internal/services` | Business rules: roles, programs, stamps and rewards, images and pictures, codes and tokens, limits, retention, the copy of the brands, what the wallets are told and when. |
| `internal/repositories` | Database access through GORM. |
| `internal/band` | Draws the band of stamps and the logos. |
| `internal/storage` | The images of the cards on local disk. |
| `internal/wallet` | The clients of Google Wallet and Apple Wallet. |
| `internal/events` | The consumer of the brand events. |
| `internal/models` | Database records, and the style and texts of a card. |
| `internal/database/databasetest` | Gives tests a fresh, migrated PostgreSQL database. |
| `migrations` | SQL migrations, embedded in the binary and applied at startup. |

## Access

The routes under `/brands` need an access token from the auth service, sent as `Authorization: Bearer <token>`. The service verifies it with the shared `JWT_SECRET` and reads the user ID from `sub` and the role from `role`. A request without a bearer token gets `401 unauthenticated`; a token that does not verify (HS256, issuer `rlxmedia-auth`, with an expiry) or has expired gets `401 invalid_token`.

Access follows the caller's role on the brand, as the brands service reports it:

| Role | What they can do |
| --- | --- |
| `viewer` | See the program and its statistics. |
| `editor` | Everything a viewer can, and change the program, see and delete cards, add stamps, give rewards and undo. |
| `owner` | Everything an editor can, and delete the program, and add and remove the [phones of the team](#team-phones). |

An administrator (token role `admin`) acts as the owner of every brand the service knows. Someone who is not a member gets `404 brand_not_found`, so they cannot tell whether the brand exists. A member whose role is too low gets `403 forbidden`.

A phone of the team has no account and no role. It signs in with a token of its own, and the routes under `/team` are all it can use.

The routes under `/public` are for customers, who have no account either. A customer's card is opened by the token its address holds (see [Codes and tokens](#codes-and-tokens)).

**The service must not be reachable from the internet.** The web app passes on what customers' phones and the wallets may ask. It also tells the service the address of a customer's device in the `X-Client-IP` header, and the service believes it. Anyone who could call the service directly could make up an address for every request and get past the limit on new cards.

## API

Errors have the shape `{"error": {"code": "...", "message": "...", "fields": {...}}}`. `fields` is present only for validation errors (status 422). Lists have the shape `{"data": [...], "meta": {"page", "per_page", "total"}}`; `per_page` is at most 100 and defaults to 20. A query parameter that is not valid is `400 invalid_query`. A body that is not valid JSON of the documented shape, or that has a field the service does not know, is `400 invalid_body`; one larger than 64 KiB is `413 body_too_large`. The routes that take images have [a limit of their own](#images). A path that matches no route is `404 not_found`; a malformed ID, code, slug or token in a path is the not-found error of what it names.

For the brand's members:

| Method | Path | Who | What it does |
| --- | --- | --- | --- |
| `GET` | `/healthz` | anyone | Liveness check. |
| `GET` | `/capabilities` | signed in | Which wallets are configured: `{"wallets": {"google": true, "apple": false}}`. |
| `GET` | `/brands/:brandId/program` | viewer | The program, or `404 program_not_found`. |
| `PUT` | `/brands/:brandId/program` | editor | Create the program (`201`) or replace its settings (`200`). |
| `DELETE` | `/brands/:brandId/program` | owner | Delete the program with all of its cards (`204`). Query: `version`. The brand can then make another. |
| `GET` | `/brands/:brandId/program/images/:kind` | viewer | An image of the card as a PNG file, or `404 image_not_found`. |
| `PUT` | `/brands/:brandId/program/images/:kind` | editor | Set or replace it. Query: `version`, and `design_id` with `design_version` for a background made from a design. Body: multipart form with the PNG in `file`. Answers with the program. |
| `DELETE` | `/brands/:brandId/program/images/:kind` | editor | Take it off the card. Query: `version`. Answers with the program. |
| `GET` | `/brands/:brandId/program/pictures/:name` | viewer | A picture of its cards as they look now, also of a draft. See [Pictures](#pictures). |
| `POST` | `/brands/:brandId/program/preview` | editor | Draw a band that is not saved, as a PNG file. See [Pictures](#pictures). |
| `GET` | `/brands/:brandId/loyalty-stats` | viewer | Counts over the cards that still exist: `cards`, `cards_in_round` (with at least one stamp), `stamps`, `rewards_earned`, `rewards_claimed`. |
| `GET` | `/brands/:brandId/wallets` | viewer | For each wallet whether it is `configured` and its `problems`: `about` the `program` or its `cards`, how many (`count`) and the wallet's own words (`error`). Apple's has `expires_at`, when its certificate stops working. |
| `GET` | `/brands/:brandId/cards` | editor | The cards. Query: `q`, `sort`, `page`, `per_page`. |
| `GET` | `/brands/:brandId/cards/:code` | editor | One card with its last 20 actions. |
| `DELETE` | `/brands/:brandId/cards/:code` | editor | Delete a card (`204`). |
| `POST` | `/brands/:brandId/cards/:code/stamps` | editor | Add stamps. Body: `count`, 1 to 10. Needs an `Idempotency-Key`. |
| `POST` | `/brands/:brandId/cards/:code/claims` | editor | Give a reward. Optional body: `reward_id`; without it the oldest is given. Needs an `Idempotency-Key`. |
| `POST` | `/brands/:brandId/card-events/:id/undo` | editor | Undo an action. |
| `GET` | `/brands/:brandId/team-devices` | owner | The phones of the team and the links that can still be opened, the newest first. Query: `page`, `per_page`. |
| `POST` | `/brands/:brandId/team-devices` | owner | Make a link for a phone. Body: `name`, who has it, 1 to 40 characters. Answers `201` with the `device` and its `invite_url`, which is not shown again. |
| `DELETE` | `/brands/:brandId/team-devices/:id` | owner | Remove a phone, or take back a link (`204`). |

`q` matches anywhere in the first name, regardless of case, or the start of the code. `sort` accepts `first_name`, `visits`, `created_at` or `updated_at`, with a leading `-` for descending; the default is `-updated_at`.

For the phones of the team, with `Authorization: Device <token>`:

| Method | Path | What it does |
| --- | --- | --- |
| `GET` | `/team` | The phone's `name`, its `brand_name`, and the `program_name` and `program_status`. |
| `DELETE` | `/team` | Take this phone off the team (`204`). |
| `GET` | `/team/cards/:code` | A card, without its actions. |
| `POST` | `/team/cards/:code/stamps`, `/team/cards/:code/claims` | As for members. |
| `POST` | `/team/card-events/:id/undo` | Undo what this phone did. What someone else did is `403 not_yours`. |

For customers and for phones that open a link:

| Method | Path | What it does |
| --- | --- | --- |
| `GET` | `/public/programs/:slug` | The program as a customer sees it. A draft is `404 program_not_found`. |
| `GET` | `/public/programs/:slug/images/:version/:name` | A picture of its cards. See [Pictures](#pictures). |
| `POST` | `/public/programs/:slug/cards` | Get a card. Body: `first_name` and `accepted_terms`, which must be `true`. Answers `201` with `token` and `card`. |
| `GET` | `/public/cards/:token` | The customer's card. |
| `DELETE` | `/public/cards/:token` | Delete it (`204`). |
| `POST` | `/public/cards/:token/google` | Put it into Google Wallet. Answers with `save_url`, where the customer saves it to their phone. |
| `GET` | `/public/cards/:token/apple` | The card as a signed `.pkpass` file for Apple Wallet. |
| `POST` | `/public/team-devices` | Open the link of a phone. Body: `code`, the end of the link. Answers with the phone's `token`, or `404 invite_not_found`. |

For devices with a card in Apple Wallet, under `/apple`. The paths and answers are [Apple's](https://developer.apple.com/documentation/walletpasses/adding-a-web-service-to-update-passes), and a device looks at little but the status. A signed request needs `Authorization: ApplePass <token>` with the token in the card, or gets `401`:

| Method | Path | Signed | What it does |
| --- | --- | --- | --- |
| `POST` | `/v1/devices/:device/registrations/:passType/:serial` | yes | A device holds a card. Body: `pushToken`. `201`, or `200` when it was known. |
| `DELETE` | `/v1/devices/:device/registrations/:passType/:serial` | yes | It no longer does. |
| `GET` | `/v1/devices/:device/registrations/:passType` | no | Which of its cards changed. Query: `passesUpdatedSince`, a tag from an earlier answer. `204` for none. |
| `GET` | `/v1/passes/:passType/:serial` | yes | The card as it is now, or `304` for one that has not changed since `If-Modified-Since`. |
| `POST` | `/v1/log` | no | What went wrong on a device. At most 60 messages an hour are logged. |

### The program

A brand has at most one program at a time. Deleting it ends every card customers have and the address on its posters: a program made after it gets an address of its own. The phones of the team stay. `PUT` sends all of it, every time:

```json
{
  "version": 3,
  "status": "active",
  "name": "Coffee card",
  "display_name": null,
  "reward": "O cafea gratuită",
  "stamps_required": 8,
  "daily_limit": 1,
  "timezone": "Europe/Bucharest",
  "locale": "ro",
  "style": {
    "version": 1,
    "background": "#1f6f4a",
    "text": "#ffffff",
    "label": "#d9e8df",
    "stamp": "#f2c14e",
    "empty": "#2e8560",
    "overlay": "#000000",
    "overlay_opacity": 20,
    "logo_background": "#1f6f4a",
    "backdrop": "color",
    "stamp_mark": "icon",
    "icon": "coffee",
    "shape": "circle",
    "empty_slot": "outline",
    "rows": "auto",
    "align": "center",
    "size": 80
  },
  "texts": {
    "version": 1,
    "stamps_label": "Ștampile",
    "rewards_label": "Premii",
    "reward_message": "Ai câștigat un premiu",
    "terms": "",
    "contact": "",
    "operator": "",
    "links": [{ "label": "Site", "url": "https://northwind.example" }]
  }
}
```

`version` is the version the client last read. It is left out to create the program; if there is one already, or the stored version is another, the answer is `409 version_conflict`. The response adds `id`, `brand_id`, `slug`, `join_url` (where customers get a card), `images` (which of the four the card has), `background_design` (the `id` and `version` of the design the background was made from, or `null`), `design_version`, `created_by`, `created_at` and `updated_at`. A save that changes nothing keeps the version. `design_version` grows with every change that shows on the card, which is all of them but `status` and `timezone`.

| Field | Rules |
| --- | --- |
| `status` | `draft`, `active` or `paused`. A program that left `draft` cannot go back to it. |
| `name` | One line, 1 to 60 characters. |
| `display_name` | The brand's name on the card, one line, 1 to 60 characters. `null` shows the name the brand has in rlx media. |
| `reward` | One line, 1 to 80 characters. |
| `stamps_required` | 3 to 12. |
| `daily_limit` | 1 to 10, or `null` for no limit. Left out, it is 1. |
| `timezone` | A name from the IANA time zone database. Left out, it is `Europe/Bucharest`. |
| `locale` | `ro` or `en`, the language of the customers' pages. Left out, it is `ro`. |
| `style` colors | `#rrggbb`. `overlay` lies over the background of the band of stamps. |
| `style.overlay_opacity` | 0 to 100. The overlay only shows over an image. |
| `style.logo_background` | The color behind a logo with see-through parts. |
| `style.backdrop` | What the stamps stand on: `color`, the card's own, or `image`. |
| `style.stamp_mark` | What a stamp shows: `icon`, `logo` or `image`. |
| `style.icon` | The name of a file in `internal/band/icons`, such as `coffee`. |
| `style.shape` | `circle`, `rounded`, `square` or `none`. |
| `style.empty_slot` | What a place without a stamp shows: `outline`, `faded` or `image`. |
| `style.rows`, `style.align` | `auto`, `one` or `two`; `left`, `center` or `right`. |
| `style.size` | 50 to 100, a percentage of the largest size that fits. |
| `texts.stamps_label`, `texts.rewards_label` | One line, 1 to 20 characters. |
| `texts.reward_message` | One line, 1 to 120 characters. |
| `texts.terms`, `texts.contact` | At most 2000 and 300 characters. |
| `texts.operator` | Who answers for the customers' data and how to reach them, at most 300 characters. The web app shows it where it says what is kept. |
| `texts.links` | At most 5, each with a `label` of 1 to 40 characters and an `http` or `https` `url` of at most 500. |

`style` and `texts` have a `version` of their own, always 1 for now, so their shape can change later. Surrounding spaces are trimmed and colors are stored in lower case.

`slug` names the program in the address customers open. It is made from the brand's name when the program is created, with a random ending if it is taken, and never changes, because it is printed on posters.

### Images

A brand can give its card four images: `logo`, `stamp`, `empty` (a place without a stamp) and `background`. Each is a PNG of at most 8 MB and 4 million pixels, checked before it is decoded: anything else is `422 validation_failed`, a larger one `413 image_too_large`. The web app makes them from what the brand picks. Setting or removing one asks for the program's `version`, like saving it, and counts as a change of the program and its design.

The style says where the images are used, and it can name one that is not there. The card is then drawn without it: a stamp shows the icon, an empty place its outline and the band the card's color.

Files are stored in `STORAGE_DIR` under names the service generates, never under the client's file name. A replaced file is removed after the change commits, and those of a deleted program go with its row.

### Pictures

The service draws the pictures of a card itself, so its web page, both wallets and the editor's preview show the same thing. The band is the wide picture with the stamps. `:name` is one of:

| Name | Pixels | What it is |
| --- | --- | --- |
| `hero-<n>-of-<N>.png` | 1032 x 812 | The band for Google Wallet, with `n` of `N` places stamped. |
| `strip-<n>-of-<N>.png` | 1125 x 432 | The band for the card's web page, the same as Apple Wallet's. |
| `logo.png` | 660 x 660 | The logo for Google Wallet, which cuts a circle out of it. A brand without a logo gets the icon of its stamps. |
| `wide-logo.png` | at most 480 x 150 | The logo as it stands in the corner of the card. |

`:version` is the program's `design_version`, so a changed card has new addresses and the old ones can be cached for good. An older version answers with the card as it is now and is not cached. A name or version that does not exist is `404 picture_not_found`. The pictures drawn last are kept in memory, up to 64 MB.

The preview takes a multipart form. `drawing` holds the band as JSON, and `logo`, `stamp`, `empty` and `background` hold images that are not saved yet. An image that is left out is the saved one, and an empty field stands for one that was taken away.

```json
{ "band": "google", "stamps": 5, "stamps_required": 8, "style": { "version": 1 } }
```

`band` is `google` or `apple`, and `style` is a whole style as above.

### Cards

A card as a member sees it. A single card adds `events`:

```json
{
  "code": "K7P4QX2M",
  "first_name": "Maria",
  "stamps": 3,
  "stamps_required": 8,
  "reward": "O cafea gratuită",
  "visits": 12,
  "unused_rewards": 1,
  "rewards": [{ "id": "01a4d0c2-1f6e-7a51-9c1b-5a0f2f3f9d10", "title": "O cafea gratuită" }],
  "remaining_today": 0,
  "created_at": "2026-11-04T09:00:00Z",
  "updated_at": "2026-12-20T07:41:12.300411Z"
}
```

`stamps_required` and `reward` are those of the round the card is in. `visits` is how many times it was stamped, however many stamps each time. `remaining_today` is `null` when the program has no daily limit. `updated_at` is when the card was last used. In a list, `rewards` and `remaining_today` are left out.

Stamps, claims and undoing answer with the action and the card after it, `{"event": {...}, "card": {...}}`, with status `201` for the first two and `200` for undoing. An action has `id`, `type` (`stamp` or `claim`), `count`, `actor_id`, `actor_name` (of a phone of the team, `null` for a member, whose name this service does not know), `rewards` (the ones it earned or gave), `created_at` and `undone_at`.

## Rules

- **Rounds.** Each card keeps the number of stamps and the reward it was promised for the round it is in. A change of the program applies from the card's next round, so nobody loses what they were promised. A card without stamps takes the new values at once.
- **Stamps** are added one by one. The one that fills the round earns a reward with the round's text, empties the card and starts a round with the program's current values, so one action can earn several rewards. An unused reward does not stop the stamps; rewards add up.
- **Daily limit.** How many stamps one card can get in a calendar day of the program's time zone. An action that would go over it adds nothing and gets `409 daily_limit_reached`. Undone stamps do not count.
- **Rewards** keep their text whatever happens to the program. Without one to give, a claim is `409 no_reward`; a `reward_id` that is not an unused reward of the card is `404 reward_not_found`.
- **Undoing** is for the latest action on a card that was not undone, up to two minutes after it. It brings back the round, the visits and the rewards from before. Otherwise it is `409 already_undone`, `undo_expired` or `not_latest`, checked in this order. A card left without stamps follows the program as it is now.
- **States.** New cards and stamps need an `active` program (`409 program_not_active`). In a `paused` one the rewards can still be given, actions can be undone and customers can open their cards.
- **Other brands.** A card is always looked up in the brand of the path. Another brand's card is `404 card_not_found`, also for someone who works at both.

### Sending an action again

Stamps and claims need an `Idempotency-Key` header, a UUID the client makes when the person confirms (`400 invalid_idempotency_key` without one). Sending the same request with the same key again does nothing and answers with the same action and the card as it is now, so a client that lost the connection can safely retry. A key that was used for anything else in the brand, such as another card or another count, is `409 idempotency_conflict`.

### Actions at the same time

Every action locks the card's row, so actions on one card run one after the other. It also keeps the program from being saved until it is done. The program is always locked before the card.

### Codes and tokens

- **Code:** 8 random characters without I, O, 0 and 1. Letter case, spaces and hyphens do not matter when it is typed. The code names the card and grants nothing: using it takes a member of the brand.
- **Token:** the card's ID and its HMAC-SHA256 signature, made with `CARD_TOKEN_SECRET`. It opens the customer's card and can delete it, so it must never be in the QR code. Changing the secret stops every link customers already have.

Tokens and first names are never logged. Requests are logged with the route they matched instead of their address, and slow queries without their values.

### Team phones

Whoever works at the counter does not need an account: the owner makes a link for their phone. It works once, for 15 minutes, and the phone that opens it gets a token. With that it can find a card by its code, stamp it, give its rewards and undo what it did itself, for this brand only. It cannot list the customers or see what others did.

The code in the link and the token are 32 random bytes each, and only their SHA-256 sums are stored. An owner sees when each phone was last used, to the minute, and removes one that is lost or whose owner left: its token stops working at once, and what it did keeps its name in the history. A brand can have 50 phones and open links.

### Limits

- 30 new cards per hour for each connection and program, then `429 too_many_cards`. The addresses of one IPv6 /64 network count as one connection.
- 20 codes that name no card per member or phone in 15 minutes, then `429 too_many_lookups` for every code until some time has passed, so cards cannot be found by trying codes.
- 10 times in 10 minutes that a card can be put into Google Wallet, then `429 too_many_saves`. Google allows so many requests for all brands together.

The counts are in the memory of the process: they start over when it restarts, and several copies of the service would each count on their own.

## Google Wallet

A program is a loyalty class at Google and a card a loyalty object, made when a customer first asks for theirs. From then on Google is told about every change of the card. A wallet that is not configured is off: its route answers `503 not_configured`, the web app shows no button and everything else works.

- **Nobody waits for Google.** A change writes a row into `wallet_jobs` in its own transaction, and a worker sends it a moment later, always as things are by then. A change that joins a waiting row is sent with it. While a worker is busy with a row no other takes it, and what changed meanwhile is sent right after.
- **Notifications.** The phone only rings for an earned reward, and only while the reward is still there. Google allows three a day for each card; after that the card changes silently.
- **A new look** goes to Google once, 5 seconds after the last change so that settings and images count as one, and then to the cards, 8 a second and without a notification. Google takes 20 requests a second in all. The pictures have the design version in their address, so Google loads the new ones.
- **Problems.** When Google is busy or cannot be reached, the job is tried again after 5 seconds, then after twice as long each time, up to an hour. A refusal is final until the program or the card changes or the service restarts. Google's reason is kept in `last_error` and shown on the page of the program.
- **Deleted cards** become inactive at Google and lose everything about the customer. Google has no way to delete them altogether.

To turn Google Wallet on:

1. Make a [Google Wallet API issuer account](https://pay.google.com/business/console) and note the issuer ID.
2. In a Google Cloud project, enable the Google Wallet API and make a service account with a JSON key. In the Google Pay & Wallet console, under Users, [invite its email address](https://developers.google.com/wallet/retail/loyalty-cards/getting-started/auth/rest) with the access level Developer.
3. Put the key file in a folder outside of the repository, set `GOOGLE_WALLET_ISSUER_ID` and `GOOGLE_WALLET_CREDENTIALS_FILE`, and set `PUBLIC_URL` to an https address that Google can reach. It loads the pictures from there. In Docker, `WALLET_KEYS_DIR` names the folder, which the service sees as `/keys`.
4. A new issuer account is in [demo mode](https://developers.google.com/wallet/retail/loyalty-cards/getting-started/issuer-onboarding): only its admins, developers and test accounts can save a card. Ask for publishing access before real customers do.

To try it from a computer at home, open a tunnel to the web app and set `PUBLIC_URL` to the tunnel's https address. The code follows the [REST reference](https://developers.google.com/wallet/reference/rest/v1/loyaltyobject), the [save links](https://developers.google.com/wallet/retail/loyalty-cards/use-cases/jwt) and the [design rules](https://developers.google.com/wallet/retail/loyalty-cards/resources/brand-guidelines). It was tested against a stand-in for Google, not yet with a real issuer account.

## Apple Wallet

A card is a store card pass: a file signed by the service, which the customer adds to their iPhone. The pass names the service, and every device that holds it registers there. When the card changes, the service sends each of them an empty notification through Apple, and the device fetches the new pass. It shares the queue, the pace and the retries of Google Wallet, but not its worker, so one wallet that is down does not hold up the other.

- **The address in the card.** A pass holds `PUBLIC_URL` with `/wallet/apple`, where the web app passes Apple's requests on. It cannot change once the card is on a phone: moving to another address leaves the cards there without updates.
- **Notifications.** An earned reward is written on the back of the card, and the phone shows it with the brand's own message. Everything else changes silently.
- **Codes.** The card proves itself with a signature made with `CARD_TOKEN_SECRET`, which is worth nothing on the customer's page.
- **A card that was just added** is asked for again right after, since it may have been stamped while the customer was looking at it.
- **Deleted cards** stay on the phone until the customer removes them, marked as no longer valid and without the name.
- **The certificate** ends on a day that Apple sets. The service says so in its log 30 days before it ends, the web app on the page of the program, and the service does not start with one that has ended. Cards on phones keep working with a new certificate for the same pass type.

To turn it on:

1. Join the [Apple Developer Program](https://developer.apple.com/programs/) and note the team ID.
2. Under Certificates, Identifiers & Profiles, [make a Pass Type ID](https://developer.apple.com/documentation/walletpasses/building-a-pass), such as `pass.com.example.cards`, and a certificate for it. Export its private key as a PEM file without a password.
3. Download Apple's intermediate WWDR certificate that the certificate names as its issuer from the [certificate authority page](https://www.apple.com/certificateauthority/).
4. Put the three files in the folder outside of the repository, and set the five `APPLE_` variables and an https `PUBLIC_URL`. The service checks that the files belong together when it starts.
5. Add Apple's badge to the web app (see [its README](../../web/README.md#loyalty-cards)). Without it customers see no button.

Notifications only work with real Apple keys, also while testing. The code was tested against a stand-in for Apple's push service and with OpenSSL, not yet with a real certificate or iPhone. Two things to look at there: Apple does not document the `apns-push-type` for passes, and the band may look different on recent versions of iOS.

## What is kept, and for how long

What the service knows about a customer is the first name they gave. With the card in Apple Wallet, it also keeps the name Apple gives their device and the code that notifications go to, until the card is taken off the device or deleted for good. Of the team it knows the names the owner gave their phones, until the brand is deleted. The privacy page of the web app (`/join/{slug}/privacy`) tells customers the same, so a change here belongs there too.

| What | When it goes |
| --- | --- |
| A card its customer or a member deletes | The first name at once, the row after 30 days. |
| A deleted program with its cards, also when its brand is deleted | The first names at once, the rows and the pictures after 30 days. |
| A card that was never stamped | Deleted 30 days after it was made. |
| A card that is not used | Deleted 2 years after its last use. |
| The address a card was taken from | An hour later. It is only in memory, for the limit on new cards. |

A deleted card cannot be opened or found from the first moment. Its row stays 30 days so the wallets can be told about it. The rules are applied when the service starts and once a day after that. Making, stamping and claiming count as use, and so does undoing; saving the program does not.

## Events consumed

The service reads `brands.brands` as the consumer group `loyalty`, from the first offset, and keeps a copy of the brands' names and memberships.

| Type | What the service does |
| --- | --- |
| `brand.created`, `brand.updated` | Stores the name, unless the stored one is newer, and the owner as a member with the role `owner`. |
| `brand.collaborator_added`, `brand.collaborator_updated` | Stores the member with their role. |
| `brand.collaborator_removed` | Removes the member. |
| `brand.deleted` | Removes the copy of the brand, closes its program and deletes its cards. |

A brand created a moment ago may not have arrived yet; its requests get `404` until the event does. The service only knows the brands whose events Kafka still has. Kafka deletes old events, after seven days unless it is configured otherwise, so a brand from before the service was first started becomes known, with its owner, at its next `brand.updated`, and its collaborators at the next change of their role.

Each event ID is recorded in `processed_events` in the same transaction as its change, and an ID already recorded is skipped. The offset is committed only after that transaction, so a crash repeats an event instead of losing it. An event that fails is retried with backoff; one that can never apply (not a valid envelope, missing a brand, owner or user ID, or a collaborator event with a role other than `owner`, `editor` or `viewer`) is logged and skipped. Other brand events are ignored.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `DATABASE_URL` | required | PostgreSQL connection URL. |
| `JWT_SECRET` | required | The auth service's signing secret, at least 32 characters. |
| `CARD_TOKEN_SECRET` | required | Signs the tokens of the customers' cards, at least 32 characters. |
| `STORAGE_DIR` | required | Directory for the images of the cards. Created if missing; must be writable. |
| `PUBLIC_URL` | `http://localhost:3000` | The web app's address, as customers' phones reach it. Must be https when a wallet is configured. |
| `GOOGLE_WALLET_ISSUER_ID` | off | The issuer's number. Set together with the next one, or the service does not start. |
| `GOOGLE_WALLET_CREDENTIALS_FILE` | off | Path of the service account's JSON key file. |
| `APPLE_PASS_TYPE_ID`, `APPLE_TEAM_ID` | off | The pass type and the team it belongs to. Set all five, or the service does not start. |
| `APPLE_PASS_CERT_FILE`, `APPLE_WWDR_CERT_FILE` | off | Paths of the pass type's certificate and of Apple's certificate above it, as PEM or `.cer` files. |
| `APPLE_PASS_KEY_FILE` | off | Path of the certificate's private key, a PEM file without a password. |
| `KAFKA_BROKERS` | `localhost:29092` | Comma-separated broker addresses. |
| `PORT` | `8088` | HTTP port. |

`devbox run up` runs the service in Docker as `loyalty` on port 8088, against the `loyalty-db` database (PostgreSQL 17, published on `localhost:5440`). The images live in the `loyalty-files` volume there. `devbox run loyalty` runs it on the host against the `loyalty-db` container, with the images in `services/loyalty/.data`, which git ignores.

## Tests

`go test ./...` runs the unit tests. The tests of programs, stamps, rewards, undoing, the daily limit at midnight and at clock changes, actions at the same time, repeated keys, access per role, retention, the brand events (a redelivered event ID is ignored), the images and the HTTP API need PostgreSQL and are skipped unless `TEST_DATABASE_URL` is set. From the repository root:

```sh
devbox run test-db
```

This starts the databases from `docker-compose.yml` and runs every service's tests against its own one. Each test creates its own database next to the `loyalty` one (`loyalty_test_<random>`), applies the migrations and drops it at the end, so the development data is never touched. Set `LOYALTY_TEST_DATABASE_URL` to point the script at another server; any PostgreSQL role with the `CREATEDB` privilege works.

## Migrations

Pending migrations run when the service starts. To add one, from this directory:

```sh
migrate create -ext sql -dir migrations -seq <name>
```

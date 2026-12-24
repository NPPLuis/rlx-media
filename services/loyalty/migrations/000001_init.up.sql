-- A brand's loyalty program: its rules and what its card looks like. A brand
-- has at most one.
CREATE TABLE programs (
    id              uuid PRIMARY KEY,
    brand_id        uuid        NOT NULL UNIQUE,
    -- Names the program in the address on the brand's posters, so it never
    -- changes once made.
    slug            text        NOT NULL UNIQUE
        CHECK (char_length(slug) <= 60 AND slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    status          text        NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'active', 'paused')),
    name            text        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 60),
    -- The brand's name on the card. NULL shows the name the brand has in
    -- rlx media.
    display_name    text        CHECK (char_length(display_name) BETWEEN 1 AND 60),
    reward          text        NOT NULL CHECK (char_length(reward) BETWEEN 1 AND 80),
    stamps_required integer     NOT NULL CHECK (stamps_required BETWEEN 3 AND 12),
    -- Stamps one card can get per calendar day in the program's time zone.
    -- NULL means no limit.
    daily_limit     integer     DEFAULT 1 CHECK (daily_limit BETWEEN 1 AND 10),
    timezone        text        NOT NULL DEFAULT 'Europe/Bucharest',
    locale          text        NOT NULL DEFAULT 'ro' CHECK (locale IN ('ro', 'en')),
    -- Versioned documents whose fields the service checks one by one.
    style           jsonb       NOT NULL CHECK (jsonb_typeof(style) = 'object'),
    texts           jsonb       NOT NULL CHECK (jsonb_typeof(texts) = 'object'),
    -- Images in the service's own file store.
    logo_key        text,
    stamp_key       text,
    empty_key       text,
    background_key  text,
    -- The design the background was made from, when it came from one.
    background_design_id      uuid,
    background_design_version integer CHECK (background_design_version >= 1),
    -- Bumped by every change that shows on the card, so its pictures can be
    -- cached by it.
    design_version  integer     NOT NULL DEFAULT 1 CHECK (design_version >= 1),
    -- Bumped by every change, so two editors cannot overwrite each other.
    version         integer     NOT NULL DEFAULT 1 CHECK (version >= 1),
    created_by      uuid        NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    -- Set when the brand is deleted. The row goes some time later.
    closed_at       timestamptz
);

CREATE TABLE cards (
    id                    uuid PRIMARY KEY,
    program_id            uuid        NOT NULL REFERENCES programs (id) ON DELETE CASCADE,
    brand_id              uuid        NOT NULL,
    -- What the QR code holds and what a person reads out. It grants nothing.
    -- The letters leave out I and O, the digits 0 and 1.
    code                  text        NOT NULL UNIQUE CHECK (code ~ '^[A-HJ-NP-Z2-9]{8}$'),
    first_name            text        NOT NULL,
    stamps                integer     NOT NULL DEFAULT 0,
    -- What the customer was promised for the round they are in. The
    -- program's current rules apply from the next round.
    round_stamps_required integer     NOT NULL CHECK (round_stamps_required BETWEEN 3 AND 12),
    round_reward          text        NOT NULL CHECK (char_length(round_reward) BETWEEN 1 AND 80),
    -- How many times the card was stamped, however many stamps each time.
    visits                integer     NOT NULL DEFAULT 0 CHECK (visits >= 0),
    -- Bumped by every change of the card, so a wallet update knows whether it
    -- is still the latest.
    revision              integer     NOT NULL DEFAULT 1 CHECK (revision >= 1),
    google_saved          boolean     NOT NULL DEFAULT false,
    created_at            timestamptz NOT NULL DEFAULT now(),
    -- When the card was last used: made, stamped, given a reward or undone.
    -- Saving the program does not touch it.
    updated_at            timestamptz NOT NULL DEFAULT now(),
    -- A deleted card loses its first name at once and its row some time later.
    deleted_at            timestamptz,
    CHECK (stamps >= 0 AND stamps < round_stamps_required),
    CHECK (
        (deleted_at IS NULL AND char_length(first_name) BETWEEN 1 AND 40)
        OR (deleted_at IS NOT NULL AND first_name = '')
    )
);

CREATE INDEX cards_program_id_idx ON cards (program_id);
CREATE INDEX cards_brand_id_updated_at_idx ON cards (brand_id, updated_at);
CREATE INDEX cards_deleted_at_idx ON cards (deleted_at) WHERE deleted_at IS NOT NULL;

-- What members did to a card, each with the state of the card before it, so
-- undoing an action puts that state back.
CREATE TABLE card_events (
    id                         uuid PRIMARY KEY,
    card_id                    uuid        NOT NULL REFERENCES cards (id) ON DELETE CASCADE,
    type                       text        NOT NULL CHECK (type IN ('stamp', 'claim')),
    -- Stamps added. A claim gives one reward.
    count                      integer     NOT NULL CHECK (count BETWEEN 1 AND 10),
    actor_id                   uuid        NOT NULL,
    -- Made by the client when the person confirms, so a request that is sent
    -- again does nothing twice.
    idempotency_key            uuid        NOT NULL,
    undone_at                  timestamptz,
    created_at                 timestamptz NOT NULL,
    prev_stamps                integer     NOT NULL CHECK (prev_stamps >= 0),
    prev_round_stamps_required integer     NOT NULL CHECK (prev_round_stamps_required BETWEEN 3 AND 12),
    prev_round_reward          text        NOT NULL CHECK (char_length(prev_round_reward) BETWEEN 1 AND 80),
    prev_visits                integer     NOT NULL CHECK (prev_visits >= 0),
    CHECK (type = 'stamp' OR count = 1),
    UNIQUE (card_id, idempotency_key)
);

CREATE INDEX card_events_card_id_created_at_idx ON card_events (card_id, created_at);
CREATE INDEX card_events_idempotency_key_idx ON card_events (idempotency_key);

-- Rewards cards have earned. The title stays what the round promised.
CREATE TABLE card_rewards (
    id               uuid PRIMARY KEY,
    card_id          uuid NOT NULL REFERENCES cards (id) ON DELETE CASCADE,
    title            text NOT NULL CHECK (char_length(title) BETWEEN 1 AND 80),
    earned_event_id  uuid NOT NULL REFERENCES card_events (id) ON DELETE CASCADE,
    -- NULL until the reward is given to the customer.
    claimed_event_id uuid UNIQUE REFERENCES card_events (id) ON DELETE CASCADE
);

CREATE INDEX card_rewards_card_id_idx ON card_rewards (card_id);
CREATE INDEX card_rewards_earned_event_id_idx ON card_rewards (earned_event_id);

-- A copy of the brands' names from the brands.brands events.
CREATE TABLE brands (
    id         uuid PRIMARY KEY,
    name       text        NOT NULL,
    updated_at timestamptz NOT NULL
);

-- A copy of the brand memberships from the brands.brands events. Every live
-- brand has its owner here, so a brand without rows is unknown.
CREATE TABLE brand_members (
    brand_id uuid NOT NULL,
    user_id  uuid NOT NULL,
    role     text NOT NULL CHECK (role IN ('owner', 'editor', 'viewer')),
    PRIMARY KEY (brand_id, user_id)
);

CREATE INDEX brand_members_user_id_idx ON brand_members (user_id);

-- Consumed event IDs, so a redelivered event is applied once.
CREATE TABLE processed_events (
    id           uuid PRIMARY KEY,
    processed_at timestamptz NOT NULL DEFAULT now()
);

-- What the wallets still have to be told, one row per program or card: a
-- newer change replaces the one that is waiting.
CREATE TABLE wallet_jobs (
    kind       text        NOT NULL CHECK (kind IN ('google_class', 'google_object', 'apple_push')),
    -- The program for google_class, the card for the others.
    target_id  uuid        NOT NULL,
    revision   integer     NOT NULL CHECK (revision >= 1),
    -- Whether the customer's phone should announce the change.
    notify     boolean     NOT NULL DEFAULT false,
    attempts   integer     NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    run_after  timestamptz NOT NULL DEFAULT now(),
    last_error text,
    PRIMARY KEY (kind, target_id)
);

CREATE INDEX wallet_jobs_run_after_idx ON wallet_jobs (run_after);

-- Phones and watches that hold a card in Apple Wallet.
CREATE TABLE apple_devices (
    -- The device library identifier Apple Wallet sends.
    id         text PRIMARY KEY,
    push_token text        NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE apple_registrations (
    device_id text NOT NULL REFERENCES apple_devices (id) ON DELETE CASCADE,
    card_id   uuid NOT NULL REFERENCES cards (id) ON DELETE CASCADE,
    PRIMARY KEY (device_id, card_id)
);

CREATE INDEX apple_registrations_card_id_idx ON apple_registrations (card_id);

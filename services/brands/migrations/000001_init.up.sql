CREATE TABLE brands (
    id                uuid PRIMARY KEY,
    name              text        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
    -- A BlockNote document: an array of blocks.
    description       jsonb       NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(description) = 'array'),
    -- [{"name": "...", "hex": "#rrggbb"}]
    colors            jsonb       NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(colors) = 'array'),
    logo_key          text,
    logo_content_type text,
    owner_id          uuid        NOT NULL,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX brands_owner_id_idx ON brands (owner_id);

CREATE TABLE brand_members (
    brand_id   uuid        NOT NULL REFERENCES brands (id) ON DELETE CASCADE,
    user_id    uuid        NOT NULL,
    role       text        NOT NULL CHECK (role IN ('owner', 'editor', 'viewer')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (brand_id, user_id)
);

CREATE INDEX brand_members_user_id_idx ON brand_members (user_id);

CREATE TABLE resources (
    id           uuid PRIMARY KEY,
    brand_id     uuid        NOT NULL REFERENCES brands (id) ON DELETE CASCADE,
    name         text        NOT NULL,
    content_type text        NOT NULL,
    size_bytes   bigint      NOT NULL CHECK (size_bytes > 0),
    storage_key  text        NOT NULL UNIQUE,
    uploaded_by  uuid        NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX resources_brand_id_idx ON resources (brand_id, created_at);

-- A copy of the auth accounts, kept in step by the auth.users events.
CREATE TABLE users (
    id         uuid PRIMARY KEY,
    email      text        NOT NULL UNIQUE,
    name       text        NOT NULL,
    avatar_url text        NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL
);

-- Consumed event IDs, so a redelivered event is applied once.
CREATE TABLE processed_events (
    id           uuid PRIMARY KEY,
    processed_at timestamptz NOT NULL DEFAULT now()
);

-- Events waiting to be published to Kafka. Rows are written in the same
-- transaction as the change they describe, then relayed by the service.
CREATE TABLE outbox_events (
    id           uuid PRIMARY KEY,
    topic        text        NOT NULL,
    key          text        NOT NULL,
    type         text        NOT NULL,
    payload      jsonb       NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz
);

CREATE INDEX outbox_events_unpublished_idx ON outbox_events (created_at, id) WHERE published_at IS NULL;

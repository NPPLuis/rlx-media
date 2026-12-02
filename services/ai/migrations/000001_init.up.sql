-- A copy of the brands, kept in step by the brands.brands events: what a
-- prompt needs to follow the brand's look.
CREATE TABLE brands (
    id                uuid PRIMARY KEY,
    name              text        NOT NULL,
    short_description text        NOT NULL DEFAULT '',
    -- [{"name": "...", "hex": "#RRGGBB"}, ...]
    colors            jsonb       NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(colors) = 'array'),
    updated_at        timestamptz NOT NULL
);

-- A copy of the brand memberships, kept in step by the brands.brands events.
-- Every live brand has its owner here, so a brand without rows is unknown.
CREATE TABLE brand_members (
    brand_id uuid NOT NULL,
    user_id  uuid NOT NULL,
    role     text NOT NULL CHECK (role IN ('owner', 'editor', 'viewer')),
    PRIMARY KEY (brand_id, user_id)
);

CREATE INDEX brand_members_user_id_idx ON brand_members (user_id);

-- Generation jobs: one prompt sent to a provider and the file it returned.
CREATE TABLE jobs (
    id           uuid PRIMARY KEY,
    brand_id     uuid        NOT NULL,
    kind         text        NOT NULL CHECK (kind IN ('image', 'video', 'voice')),
    -- What the person asked for, and what was sent to the provider: the
    -- prompt with the brand's name, description and colors added.
    prompt       text        NOT NULL CHECK (char_length(prompt) BETWEEN 1 AND 4096),
    full_prompt  text        NOT NULL,
    -- The settings of the kind, such as the image size or the voice.
    options      jsonb       NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(options) = 'object'),
    provider     text        NOT NULL,
    -- queued: waiting for a worker; running; done; failed.
    status       text        NOT NULL CHECK (status IN ('queued', 'running', 'done', 'failed')),
    progress     real        NOT NULL DEFAULT 0 CHECK (progress BETWEEN 0 AND 1),
    -- Why a failed job failed, in words for the person who asked.
    error        text,
    content_type text,
    size_bytes   bigint      CHECK (size_bytes >= 0),
    -- The brands file the result was saved as, once the web app saved it.
    resource_id  uuid,
    created_by   uuid        NOT NULL,
    created_at   timestamptz NOT NULL,
    started_at   timestamptz,
    finished_at  timestamptz
);

CREATE INDEX jobs_brand_id_created_at_idx ON jobs (brand_id, created_at);
CREATE INDEX jobs_queued_idx ON jobs (created_at) WHERE status = 'queued';
CREATE INDEX jobs_resource_id_idx ON jobs (resource_id) WHERE resource_id IS NOT NULL;

-- Consumed event IDs per consumer group, so a redelivered event is applied
-- once.
CREATE TABLE processed_events (
    consumer     text        NOT NULL,
    id           uuid        NOT NULL,
    processed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (consumer, id)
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

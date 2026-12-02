CREATE TABLE designs (
    id         uuid PRIMARY KEY,
    brand_id   uuid        NOT NULL,
    name       text        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
    width      integer     NOT NULL CHECK (width BETWEEN 1 AND 10000),
    height     integer     NOT NULL CHECK (height BETWEEN 1 AND 10000),
    -- The editor's document. The service stores it as sent.
    document   jsonb       NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(document) = 'object'),
    -- Bumped by every change, so two editors cannot overwrite each other.
    version    integer     NOT NULL DEFAULT 1 CHECK (version >= 1),
    created_by uuid        NOT NULL,
    updated_by uuid        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX designs_brand_id_updated_at_idx ON designs (brand_id, updated_at);

-- A copy of the brand memberships, kept in step by the brands.brands events.
-- Every live brand has its owner here, so a brand without rows is unknown.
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

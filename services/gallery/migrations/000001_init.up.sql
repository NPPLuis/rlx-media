-- Published templates. A template is a snapshot of a design: later edits to
-- the design do not change it, and it outlives the design.
CREATE TABLE templates (
    id           uuid PRIMARY KEY,
    -- The design it was published from, cleared when that design is deleted.
    design_id    uuid UNIQUE,
    brand_id     uuid        NOT NULL,
    author_id    uuid        NOT NULL,
    type         text        NOT NULL CHECK (type IN ('design')),
    category     text        NOT NULL CHECK (category IN ('post', 'story', 'banner', 'presentation', 'print', 'other')),
    title        text        NOT NULL CHECK (char_length(title) BETWEEN 1 AND 100),
    description  text        NOT NULL DEFAULT '' CHECK (char_length(description) <= 1000),
    width        integer     NOT NULL CHECK (width BETWEEN 1 AND 10000),
    height       integer     NOT NULL CHECK (height BETWEEN 1 AND 10000),
    document     jsonb       NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(document) = 'object'),
    likes_count  integer     NOT NULL DEFAULT 0 CHECK (likes_count >= 0),
    copies_count integer     NOT NULL DEFAULT 0 CHECK (copies_count >= 0),
    published_at timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX templates_published_at_idx ON templates (published_at);
CREATE INDEX templates_likes_count_idx ON templates (likes_count);
CREATE INDEX templates_brand_id_idx ON templates (brand_id);
CREATE INDEX templates_author_id_idx ON templates (author_id);
CREATE INDEX templates_category_idx ON templates (category);

-- Tags are stored lowercase with single spaces.
CREATE TABLE template_tags (
    template_id uuid NOT NULL REFERENCES templates (id) ON DELETE CASCADE,
    tag         text NOT NULL CHECK (char_length(tag) BETWEEN 1 AND 40),
    PRIMARY KEY (template_id, tag)
);

CREATE INDEX template_tags_tag_idx ON template_tags (tag);

CREATE TABLE template_likes (
    template_id uuid        NOT NULL REFERENCES templates (id) ON DELETE CASCADE,
    user_id     uuid        NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (template_id, user_id)
);

CREATE INDEX template_likes_user_id_idx ON template_likes (user_id);

-- Designs made from a template, as the designs service reports them. One
-- row per design, so a redelivered event cannot count a copy twice.
CREATE TABLE template_copies (
    design_id   uuid PRIMARY KEY,
    template_id uuid        NOT NULL REFERENCES templates (id) ON DELETE CASCADE,
    user_id     uuid        NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX template_copies_template_id_idx ON template_copies (template_id);

-- A copy of the accounts from the auth.users events, for authors' names.
CREATE TABLE users (
    id         uuid PRIMARY KEY,
    name       text        NOT NULL,
    avatar_url text        NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL
);

-- A copy of the brands from the brands.brands events, for their names and
-- colors.
CREATE TABLE brands (
    id         uuid PRIMARY KEY,
    name       text        NOT NULL,
    colors     jsonb       NOT NULL DEFAULT '[]',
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

-- A copy of which brand each design belongs to, from the designs.designs
-- events, so publishing can check the caller's role on it.
CREATE TABLE designs (
    id       uuid PRIMARY KEY,
    brand_id uuid NOT NULL
);

CREATE INDEX designs_brand_id_idx ON designs (brand_id);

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

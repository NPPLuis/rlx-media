-- A copy of the video, audio and image files in the brands' media
-- libraries, kept in step by the brand.resource_* events, so timelines can be
-- checked against the files they use.
CREATE TABLE media (
    resource_id   uuid PRIMARY KEY,
    brand_id      uuid        NOT NULL,
    name          text        NOT NULL,
    content_type  text        NOT NULL,
    kind          text        NOT NULL CHECK (kind IN ('video', 'audio', 'image')),
    size_bytes    bigint      NOT NULL CHECK (size_bytes >= 0),
    -- What FFprobe found in the brands service; NULL when not probed.
    duration_ms   bigint      CHECK (duration_ms >= 0),
    width         integer     CHECK (width > 0),
    height        integer     CHECK (height > 0),
    has_video     boolean,
    has_audio     boolean,
    has_thumbnail boolean     NOT NULL DEFAULT false,
    added_at      timestamptz NOT NULL,
    updated_at    timestamptz NOT NULL
);

CREATE INDEX media_brand_id_kind_idx ON media (brand_id, kind);

-- Each consumer group records the events it handled on its own, so a new
-- group can replay the brand events from the start.
ALTER TABLE processed_events ADD COLUMN consumer text NOT NULL DEFAULT 'video';
ALTER TABLE processed_events ALTER COLUMN consumer DROP DEFAULT;
ALTER TABLE processed_events DROP CONSTRAINT processed_events_pkey;
ALTER TABLE processed_events ADD PRIMARY KEY (consumer, id);

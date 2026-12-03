-- Earlier states of each design, so a person can look back and restore one.
-- Saves by one person close together share a row (see the service), so an
-- autosave every second does not make a row per second.
CREATE TABLE design_versions (
    id            uuid PRIMARY KEY,
    design_id     uuid        NOT NULL REFERENCES designs (id) ON DELETE CASCADE,
    -- The design's version when this state was last saved.
    version       integer     NOT NULL CHECK (version >= 1),
    width         integer     NOT NULL CHECK (width BETWEEN 1 AND 10000),
    height        integer     NOT NULL CHECK (height BETWEEN 1 AND 10000),
    document      jsonb       NOT NULL CHECK (jsonb_typeof(document) = 'object'),
    saved_by      uuid        NOT NULL,
    -- The design version this state was restored from, for a restore.
    restored_from integer CHECK (restored_from >= 1),
    created_at    timestamptz NOT NULL,
    saved_at      timestamptz NOT NULL
);

CREATE INDEX design_versions_design_id_saved_at_idx ON design_versions (design_id, saved_at DESC, id DESC);

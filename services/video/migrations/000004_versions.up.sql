-- Earlier states of each project, so a person can look back and restore one.
-- Saves by one person close together share a row (see the service), so an
-- autosave every second does not make a row per second.
CREATE TABLE project_versions (
    id            uuid PRIMARY KEY,
    project_id    uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    -- The project's version when this state was last saved.
    version       integer     NOT NULL CHECK (version >= 1),
    width         integer     NOT NULL CHECK (width BETWEEN 16 AND 4096 AND width % 2 = 0),
    height        integer     NOT NULL CHECK (height BETWEEN 16 AND 4096 AND height % 2 = 0),
    fps           integer     NOT NULL CHECK (fps IN (24, 25, 30, 50, 60)),
    duration      bigint      NOT NULL CHECK (duration >= 0),
    document      jsonb       NOT NULL CHECK (jsonb_typeof(document) = 'object'),
    saved_by      uuid        NOT NULL,
    -- The project version this state was restored from, for a restore.
    restored_from integer CHECK (restored_from >= 1),
    created_at    timestamptz NOT NULL,
    saved_at      timestamptz NOT NULL
);

CREATE INDEX project_versions_project_id_saved_at_idx ON project_versions (project_id, saved_at DESC, id DESC);

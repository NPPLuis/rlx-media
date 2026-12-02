-- Renders of a project to an MP4 file. An export keeps a copy of the project
-- as it was when the export was asked for, so later edits do not change it.
CREATE TABLE exports (
    id              uuid PRIMARY KEY,
    project_id      uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    brand_id        uuid        NOT NULL,
    name            text        NOT NULL,
    width           integer     NOT NULL,
    height          integer     NOT NULL,
    fps             integer     NOT NULL,
    duration        bigint      NOT NULL CHECK (duration > 0),
    document        jsonb       NOT NULL,
    project_version integer     NOT NULL,
    -- waiting: the source files are being handed over; queued: ready for a
    -- worker; rendering; done; failed.
    status          text        NOT NULL CHECK (status IN ('waiting', 'queued', 'rendering', 'done', 'failed')),
    -- How much of the video is rendered, from 0 to 1.
    progress        real        NOT NULL DEFAULT 0 CHECK (progress BETWEEN 0 AND 1),
    -- Why a failed export failed, in words for the person who asked.
    error           text,
    size_bytes      bigint      CHECK (size_bytes >= 0),
    -- The brands file the result was saved as, once the web app saved it.
    resource_id     uuid,
    created_by      uuid        NOT NULL,
    created_at      timestamptz NOT NULL,
    started_at      timestamptz,
    finished_at     timestamptz
);

CREATE INDEX exports_project_id_created_at_idx ON exports (project_id, created_at);
CREATE INDEX exports_queued_idx ON exports (created_at) WHERE status = 'queued';
CREATE INDEX exports_resource_id_idx ON exports (resource_id) WHERE resource_id IS NOT NULL;

-- The files an export needs, handed over by the web app from the brands
-- service before the render starts.
CREATE TABLE export_sources (
    export_id   uuid        NOT NULL REFERENCES exports (id) ON DELETE CASCADE,
    resource_id uuid        NOT NULL,
    -- The size the brands service announced; the upload must match it.
    size_bytes  bigint      NOT NULL CHECK (size_bytes >= 0),
    -- Whether the file has sound, from the media copy at the time.
    has_audio   boolean     NOT NULL,
    received_at timestamptz,
    PRIMARY KEY (export_id, resource_id)
);

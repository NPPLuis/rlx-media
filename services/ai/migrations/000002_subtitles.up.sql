-- Subtitle jobs: a brand's video or sound file is transcribed into an SRT
-- or WebVTT file. The web app hands the file over after creating the job,
-- so such a job waits for it before it is queued.
ALTER TABLE jobs DROP CONSTRAINT jobs_kind_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_kind_check CHECK (kind IN ('image', 'video', 'voice', 'subtitles'));

ALTER TABLE jobs DROP CONSTRAINT jobs_status_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_status_check CHECK (status IN ('waiting', 'queued', 'running', 'done', 'failed'));

-- A subtitle job's prompt is optional: words and names to spell right.
ALTER TABLE jobs DROP CONSTRAINT jobs_prompt_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_prompt_check CHECK (char_length(prompt) <= 4096);
ALTER TABLE jobs ADD CONSTRAINT jobs_prompt_given_check CHECK (kind = 'subtitles' OR char_length(prompt) >= 1);

-- The brands file a subtitle job transcribes, as it was when the job was
-- made.
ALTER TABLE jobs
    ADD COLUMN source_resource_id uuid,
    ADD COLUMN source_name        text,
    ADD COLUMN source_size_bytes  bigint CHECK (source_size_bytes > 0);
ALTER TABLE jobs ADD CONSTRAINT jobs_source_check CHECK (
    (kind = 'subtitles') = (source_resource_id IS NOT NULL AND source_name IS NOT NULL AND source_size_bytes IS NOT NULL)
);

CREATE INDEX jobs_waiting_idx ON jobs (created_at) WHERE status = 'waiting';

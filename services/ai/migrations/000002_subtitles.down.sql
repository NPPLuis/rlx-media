DELETE FROM jobs WHERE kind = 'subtitles';

DROP INDEX jobs_waiting_idx;
ALTER TABLE jobs DROP CONSTRAINT jobs_source_check;
ALTER TABLE jobs
    DROP COLUMN source_resource_id,
    DROP COLUMN source_name,
    DROP COLUMN source_size_bytes;

ALTER TABLE jobs DROP CONSTRAINT jobs_prompt_given_check;
ALTER TABLE jobs DROP CONSTRAINT jobs_prompt_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_prompt_check CHECK (char_length(prompt) BETWEEN 1 AND 4096);

ALTER TABLE jobs DROP CONSTRAINT jobs_status_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_status_check CHECK (status IN ('queued', 'running', 'done', 'failed'));

ALTER TABLE jobs DROP CONSTRAINT jobs_kind_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_kind_check CHECK (kind IN ('image', 'video', 'voice'));

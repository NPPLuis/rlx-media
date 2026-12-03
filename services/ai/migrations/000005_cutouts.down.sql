DELETE FROM jobs WHERE kind = 'cutout';

ALTER TABLE jobs DROP CONSTRAINT jobs_source_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_source_check CHECK (
    (kind = 'subtitles') = (source_resource_id IS NOT NULL AND source_name IS NOT NULL AND source_size_bytes IS NOT NULL)
);

ALTER TABLE jobs DROP CONSTRAINT jobs_prompt_given_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_prompt_given_check CHECK (kind = 'subtitles' OR char_length(prompt) >= 1);

ALTER TABLE jobs DROP CONSTRAINT jobs_kind_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_kind_check CHECK (kind IN ('image', 'video', 'voice', 'subtitles'));

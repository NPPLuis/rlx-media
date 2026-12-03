-- Cutout jobs: the background of a brand's image is removed, leaving a PNG
-- with a transparent background. Like subtitle jobs, the web app hands the
-- image over after creating the job, and such a job has no prompt.
ALTER TABLE jobs DROP CONSTRAINT jobs_kind_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_kind_check CHECK (kind IN ('image', 'video', 'voice', 'subtitles', 'cutout'));

ALTER TABLE jobs DROP CONSTRAINT jobs_prompt_given_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_prompt_given_check CHECK (
    kind = 'subtitles'
    OR (kind = 'cutout' AND prompt = '')
    OR (kind NOT IN ('subtitles', 'cutout') AND char_length(prompt) >= 1)
);

ALTER TABLE jobs DROP CONSTRAINT jobs_source_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_source_check CHECK (
    (kind IN ('subtitles', 'cutout')) = (source_resource_id IS NOT NULL AND source_name IS NOT NULL AND source_size_bytes IS NOT NULL)
);

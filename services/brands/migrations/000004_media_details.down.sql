ALTER TABLE resources
    DROP COLUMN IF EXISTS thumbnail_key,
    DROP COLUMN IF EXISTS has_audio,
    DROP COLUMN IF EXISTS has_video,
    DROP COLUMN IF EXISTS height,
    DROP COLUMN IF EXISTS width,
    DROP COLUMN IF EXISTS duration_ms;

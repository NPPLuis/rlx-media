-- What FFprobe found in a video, audio or image file. Every column is NULL
-- for files that were not probed (documents, SVG images, files uploaded
-- before probing existed) or where the value does not apply.
ALTER TABLE resources
    ADD COLUMN duration_ms   bigint  CHECK (duration_ms >= 0),
    ADD COLUMN width         integer CHECK (width > 0),
    ADD COLUMN height        integer CHECK (height > 0),
    ADD COLUMN has_video     boolean,
    ADD COLUMN has_audio     boolean,
    -- A JPEG frame of a video, stored next to the files under its own key.
    ADD COLUMN thumbnail_key text;

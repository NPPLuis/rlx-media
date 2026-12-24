-- The brand's fonts: [{"name": "...", "weight": 400, "resource_id": "..."}].
-- Each entry points at a font file in the brand's library; entries with the
-- same name are the files of one family, and weight 0 marks a variable font.
ALTER TABLE brands
    ADD COLUMN fonts jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(fonts) = 'array');

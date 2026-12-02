-- The gallery template a design was copied from, if any. The template lives
-- in the gallery service, so this is a plain ID without a foreign key.
ALTER TABLE designs ADD COLUMN template_id uuid;

-- A line or two of plain text shown under the logo. The long description
-- stays the BlockNote document in description.
ALTER TABLE brands
    ADD COLUMN short_description text NOT NULL DEFAULT '' CHECK (char_length(short_description) <= 280);

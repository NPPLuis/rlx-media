-- One program per brand again: the open one, or the last that was closed.
DELETE FROM programs p USING programs other
WHERE other.brand_id = p.brand_id AND p.closed_at IS NOT NULL
    AND (other.closed_at IS NULL OR (other.closed_at, other.id) > (p.closed_at, p.id));
DROP INDEX programs_open_brand_id_idx;
ALTER TABLE programs ADD CONSTRAINT programs_brand_id_key UNIQUE (brand_id);

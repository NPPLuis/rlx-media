-- A brand can delete its program and make another one. The deleted one stays
-- for a while, closed, so only one that is open counts.
ALTER TABLE programs DROP CONSTRAINT programs_brand_id_key;
CREATE UNIQUE INDEX programs_open_brand_id_idx ON programs (brand_id) WHERE closed_at IS NULL;

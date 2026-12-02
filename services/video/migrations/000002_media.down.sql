DELETE FROM processed_events WHERE consumer <> 'video';
ALTER TABLE processed_events DROP CONSTRAINT processed_events_pkey;
ALTER TABLE processed_events ADD PRIMARY KEY (id);
ALTER TABLE processed_events DROP COLUMN consumer;
DROP TABLE IF EXISTS media;

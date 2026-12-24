-- Set while a worker is busy with the job, so that no other takes it. When a
-- worker stops halfway, the job is free again once this has passed.
ALTER TABLE wallet_jobs ADD COLUMN locked_until timestamptz;
-- Set when a wallet refused the job for good. It waits here, with the reason
-- in last_error, until the program or the card changes again.
ALTER TABLE wallet_jobs ADD COLUMN failed_at timestamptz;

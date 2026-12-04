-- The batches, a set of jobs pushed together whose last one ends the
-- batch, and what a chain's job carries of the rest of its chain:
-- jobs.go. pending counts the jobs of a batch still to run, which each
-- count off as they're done or fail for good, and the ones cancelled
-- count off together; ended_at is set by the one call that takes the last
-- of them off, which is the call that runs the batch's callbacks, so they
-- run once. callbacks is the Then, Catch and Finally to push when it
-- ends, and next the steps of a chain that haven't been pushed, with its
-- Catch, both as JSON kept as text, byte for byte as the queue wrote it.
-- prune-batches deletes the batches that ended a day ago.
ALTER TABLE jobs ADD COLUMN next TEXT;
ALTER TABLE jobs ADD COLUMN batch_id INTEGER;
CREATE TABLE batches (
	id         INTEGER PRIMARY KEY,
	name       TEXT NOT NULL DEFAULT '',
	total      INTEGER NOT NULL,
	pending    INTEGER NOT NULL,
	failed     INTEGER NOT NULL DEFAULT 0,
	keep_going INTEGER NOT NULL DEFAULT 0,
	cancelled  INTEGER NOT NULL DEFAULT 0,
	callbacks  TEXT,
	created_at INTEGER NOT NULL,
	ended_at   INTEGER
);
CREATE INDEX jobs_batch ON jobs (batch_id) WHERE batch_id IS NOT NULL;
CREATE INDEX batches_ended ON batches (ended_at);

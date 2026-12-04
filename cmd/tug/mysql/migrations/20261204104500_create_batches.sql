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
ALTER TABLE jobs ADD COLUMN next MEDIUMTEXT, ADD COLUMN batch_id BIGINT, ADD KEY jobs_batch (batch_id);
CREATE TABLE batches (
	id         BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
	name       VARCHAR(255) NOT NULL DEFAULT '',
	total      INT NOT NULL,
	pending    INT NOT NULL,
	failed     INT NOT NULL DEFAULT 0,
	keep_going TINYINT(1) NOT NULL DEFAULT 0,
	cancelled  TINYINT(1) NOT NULL DEFAULT 0,
	callbacks  TEXT,
	created_at BIGINT NOT NULL,
	ended_at   BIGINT,
	KEY batches_ended (ended_at)
) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_bin;

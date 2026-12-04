-- The batches, a set of jobs pushed together whose last one ends the
-- batch, and what a chain's job carries of the rest of its chain:
-- jobs.go. pending counts the jobs of a batch still to run, which each
-- count off as they're done or fail for good, and the ones cancelled
-- count off together; ended_at is set by the one call that takes the last
-- of them off, which is the call that runs the batch's callbacks, so they
-- run once. callbacks is the Then, Catch and Finally to push when it
-- ends, and next the steps of a chain that haven't been pushed, with its
-- Catch, both as JSON kept as text, not jsonb, which would write the JSON
-- its own way, where the queue reads back the bytes it wrote.
-- prune-batches deletes the batches that ended a day ago.
ALTER TABLE jobs ADD COLUMN next text;
ALTER TABLE jobs ADD COLUMN batch_id bigint;
CREATE TABLE batches (
	id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	name       text NOT NULL DEFAULT '',
	total      integer NOT NULL,
	pending    integer NOT NULL,
	failed     integer NOT NULL DEFAULT 0,
	keep_going boolean NOT NULL DEFAULT false,
	cancelled  boolean NOT NULL DEFAULT false,
	callbacks  text,
	created_at bigint NOT NULL,
	ended_at   bigint
);
CREATE INDEX jobs_batch ON jobs (batch_id) WHERE batch_id IS NOT NULL;
CREATE INDEX batches_ended ON batches (ended_at);

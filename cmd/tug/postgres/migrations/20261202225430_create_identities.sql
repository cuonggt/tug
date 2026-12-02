-- Each user's accounts somewhere else, which log them in: social.go. A
-- provider's subject is its own name for the person, which outlives a
-- change of their email or their username; the email is kept beside it
-- for the page to show, and is never what a login is found by.
CREATE TABLE identities (
	id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	user_id      bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	provider     text NOT NULL,
	subject      text NOT NULL,
	email        text NOT NULL DEFAULT '',
	created_at   timestamptz NOT NULL DEFAULT now(),
	last_used_at timestamptz,
	UNIQUE (provider, subject)
);
CREATE INDEX identities_user ON identities (user_id);

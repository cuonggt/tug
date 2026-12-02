-- Each user's accounts somewhere else, which log them in: social.go. A
-- provider's subject is its own name for the person, which outlives a
-- change of their email or their username; the email is kept beside it
-- for the page to show, and is never what a login is found by.
CREATE TABLE identities (
	id           INTEGER PRIMARY KEY,
	user_id      INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	provider     TEXT NOT NULL,
	subject      TEXT NOT NULL,
	email        TEXT NOT NULL DEFAULT '',
	created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	last_used_at DATETIME,
	UNIQUE (provider, subject)
);
CREATE INDEX identities_user ON identities (user_id);

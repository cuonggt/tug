-- Each user's accounts somewhere else, which log them in: social.go. A
-- provider's subject is its own name for the person, which outlives a
-- change of their email or their username; the email is kept beside it
-- for the page to show, and is never what a login is found by.
CREATE TABLE identities (
	id           BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
	user_id      BIGINT NOT NULL,
	provider     VARCHAR(32) NOT NULL,
	subject      VARCHAR(191) NOT NULL,
	email        VARCHAR(254) NOT NULL DEFAULT '',
	created_at   DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
	last_used_at DATETIME(6),
	UNIQUE KEY identities_provider (provider, subject),
	KEY identities_user (user_id),
	FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_bin;

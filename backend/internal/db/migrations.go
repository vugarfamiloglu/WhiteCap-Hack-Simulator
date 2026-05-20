package db

import "database/sql"

var schema = []string{
	`CREATE TABLE IF NOT EXISTS users (
		id            TEXT PRIMARY KEY,
		email         TEXT NOT NULL UNIQUE,
		username      TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		points        INTEGER NOT NULL DEFAULT 0,
		created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);`,

	`CREATE TABLE IF NOT EXISTS lab_progress (
		user_id         TEXT NOT NULL,
		lab_id          TEXT NOT NULL,
		status          TEXT NOT NULL DEFAULT 'in_progress',
		attempts        INTEGER NOT NULL DEFAULT 0,
		hints_used      INTEGER NOT NULL DEFAULT 0,
		points_awarded  INTEGER NOT NULL DEFAULT 0,
		started_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		solved_at       DATETIME,
		last_submission TEXT NOT NULL DEFAULT '',
		PRIMARY KEY (user_id, lab_id),
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`,
	`CREATE INDEX IF NOT EXISTS idx_progress_status ON lab_progress(user_id, status);`,

	`CREATE TABLE IF NOT EXISTS submissions (
		id         TEXT PRIMARY KEY,
		user_id    TEXT NOT NULL,
		lab_id     TEXT NOT NULL,
		payload    TEXT NOT NULL,
		success    INTEGER NOT NULL DEFAULT 0,
		feedback   TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`,
	`CREATE INDEX IF NOT EXISTS idx_submissions_user_time ON submissions(user_id, created_at DESC);`,

	`CREATE TABLE IF NOT EXISTS achievements (
		id          TEXT PRIMARY KEY,
		user_id     TEXT NOT NULL,
		code        TEXT NOT NULL,
		title       TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		icon        TEXT NOT NULL DEFAULT '',
		unlocked_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_ach_user_code ON achievements(user_id, code);`,
}

func Migrate(db *sql.DB) error {
	for _, stmt := range schema {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

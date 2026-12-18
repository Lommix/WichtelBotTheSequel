package store

import "database/sql"

func SchemaUp(db *sql.DB) error {
	sql := `
		CREATE TABLE IF NOT EXISTS parties (
			id INTEGER PRIMARY KEY UNIQUE NOT NULL,
			created INTEGER NOT NULL,
			state INTEGER NOT NULL,
			key STRING NOT NULL,
			blacklist BOOLEAN DEFAULT FALSE
		);

		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY UNIQUE NOT NULL,
			party_id INTEGER NOT NULL,
			created INTEGER NOT NULL,
			name TEXT NOT NULL,
			password TEXT NOT NULL,
			partner_id INTEGER DEFAULT 0,
			exclude_id TEXT DEFAULT 0,
			notice TEXT DEFAULT NULL,
			role INTEGER DEFAULT 0,
			CONSTRAINT party_fg FOREIGN KEY (party_id) REFERENCES parties(id) ON DELETE CASCADE
		);

		CREATE TABLE IF NOT EXISTS stats (
			id INTEGER PRIMARY KEY UNIQUE NOT NULL,
			created INTEGER NOT NULL,
			games_played INTEGER DEFAULT 0,
			user_registered INTEGER DEFAULT 0
		);

		CREATE TABLE IF NOT EXISTS sessions (
			token_hash TEXT PRIMARY KEY NOT NULL,
			user_id INTEGER NOT NULL,
			created INTEGER NOT NULL,
			expires INTEGER NOT NULL
		);
		CREATE INDEX IF NOT EXISTS sessions_user ON sessions(user_id);

		-- a deleted user or a new password ends all sessions of that user
		CREATE TRIGGER IF NOT EXISTS sessions_user_deleted AFTER DELETE ON users
		BEGIN
			DELETE FROM sessions WHERE user_id = OLD.id;
		END;
		CREATE TRIGGER IF NOT EXISTS sessions_password_changed AFTER UPDATE OF password ON users
		WHEN NEW.password IS NOT OLD.password
		BEGIN
			DELETE FROM sessions WHERE user_id = OLD.id;
		END;`
	_, err := db.Exec(sql, nil)
	return err
}

func SchemaDown(db *sql.DB) error {
	sql := `
		DROP TABLE IF EXISTS sessions;
		DROP TABLE IF EXISTS users;
		DROP TABLE IF EXISTS parties;
		DROP TABLE IF EXISTS stats;`
	_, err := db.Exec(sql, nil)
	return err
}

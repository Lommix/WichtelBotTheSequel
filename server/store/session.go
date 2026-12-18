package store

import "database/sql"

// Sessions are looked up by the SHA-256 hash of the cookie token, so a
// leaked database does not contain usable cookies.

func CreateSession(db *sql.DB, tokenHash string, userId int64, created int64, expires int64) error {
	_, err := db.Exec(
		`INSERT INTO sessions (token_hash, user_id, created, expires) VALUES (?, ?, ?, ?)`,
		tokenHash, userId, created, expires,
	)
	return err
}

// FindSession returns sql.ErrNoRows for unknown and expired sessions.
func FindSession(db *sql.DB, tokenHash string, now int64) (userId int64, expires int64, err error) {
	err = db.QueryRow(
		`SELECT user_id, expires FROM sessions WHERE token_hash = ? AND expires > ?`,
		tokenHash, now,
	).Scan(&userId, &expires)
	return userId, expires, err
}

func ExtendSession(db *sql.DB, tokenHash string, expires int64) error {
	_, err := db.Exec(`UPDATE sessions SET expires = ? WHERE token_hash = ?`, expires, tokenHash)
	return err
}

func DeleteSessionsOfUser(db *sql.DB, userId int64) error {
	_, err := db.Exec(`DELETE FROM sessions WHERE user_id = ?`, userId)
	return err
}

func DeleteExpiredSessions(db *sql.DB, now int64) (int64, error) {
	result, err := db.Exec(`DELETE FROM sessions WHERE expires <= ?`, now)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

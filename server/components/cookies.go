package components

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"lommix/wichtelbot/server/store"
	"net/http"
	"time"
)

type UserRole int

const (
	Guest UserRole = iota
	User
	Moderator
)

// A session ends after this long without a visit.
const SessionTimeout time.Duration = time.Hour * 24 * 30

// Visits extend a session at most once per interval, not on every request.
const sessionRefreshInterval time.Duration = time.Hour * 24

// The server decides when a session ends, the cookie only has to outlive it.
const cookieLifetime time.Duration = time.Hour * 24 * 365

type Session struct {
	UserId int64
	Key    string
}

// CookieJar keeps sessions in the database, so they survive restarts.
type CookieJar struct {
	Db  *sql.DB
	now func() time.Time
}

func (jar *CookieJar) clock() time.Time {
	if jar.now != nil {
		return jar.now()
	}
	return time.Now()
}

func hashToken(key string) string {
	hash := sha256.Sum256([]byte(key))
	return hex.EncodeToString(hash[:])
}

func (jar *CookieJar) CreateSession(userId int64) (Session, error) {
	session := Session{UserId: userId}

	randomBytes := make([]byte, 32)
	if _, err := rand.Read(randomBytes); err != nil {
		return session, err
	}
	session.Key = hex.EncodeToString(randomBytes)

	now := jar.clock()
	err := store.CreateSession(jar.Db, hashToken(session.Key), userId, now.Unix(), now.Add(SessionTimeout).Unix())
	return session, err
}

// UserIdByKey returns the user of a valid session and extends it.
func (jar *CookieJar) UserIdByKey(key string) (int64, bool) {
	tokenHash := hashToken(key)
	now := jar.clock()

	userId, expires, err := store.FindSession(jar.Db, tokenHash, now.Unix())
	if err != nil {
		return 0, false
	}

	renewed := now.Add(SessionTimeout).Unix()
	if renewed-expires >= int64(sessionRefreshInterval.Seconds()) {
		store.ExtendSession(jar.Db, tokenHash, renewed)
	}
	return userId, true
}

func (session *Session) IntoCookie(secure bool) http.Cookie {
	return http.Cookie{
		Name:     "user",
		Value:    session.Key,
		Path:     "/",
		Expires:  time.Now().Add(cookieLifetime),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteStrictMode,
	}
}

// DeleteSession ends all sessions of a user.
func (jar *CookieJar) DeleteSession(userId int64) error {
	return store.DeleteSessionsOfUser(jar.Db, userId)
}

func (jar *CookieJar) CleanupExpired() int {
	count, err := store.DeleteExpiredSessions(jar.Db, jar.clock().Unix())
	if err != nil {
		return 0
	}
	return int(count)
}

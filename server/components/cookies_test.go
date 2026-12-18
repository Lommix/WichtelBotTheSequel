package components

import (
	"database/sql"
	"lommix/wichtelbot/server/store"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func openSessionDb(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", filepath.Join(t.TempDir(), "sessions.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := store.SchemaUp(db); err != nil {
		t.Fatal(err)
	}
	return db
}

type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time { return c.t }

func newJar(db *sql.DB, clock *fakeClock) *CookieJar {
	return &CookieJar{Db: db, now: clock.now}
}

func login(t *testing.T, jar *CookieJar, userId int64) string {
	t.Helper()
	session, err := jar.CreateSession(userId)
	if err != nil {
		t.Fatal(err)
	}
	return session.Key
}

func assertSession(t *testing.T, jar *CookieJar, key string, want int64) {
	t.Helper()
	got, ok := jar.UserIdByKey(key)
	if want == 0 && ok {
		t.Fatalf("session for user %d still valid", got)
	}
	if want != 0 && (!ok || got != want) {
		t.Fatalf("UserIdByKey = %d, %v, want %d", got, ok, want)
	}
}

func TestSessionSurvivesRestart(t *testing.T) {
	db := openSessionDb(t)
	clock := &fakeClock{time.Now()}
	key := login(t, newJar(db, clock), 7)

	assertSession(t, newJar(db, clock), key, 7)
	assertSession(t, newJar(db, clock), "unknown", 0)
}

func TestSessionStoresOnlyTokenHash(t *testing.T) {
	db := openSessionDb(t)
	key := login(t, newJar(db, &fakeClock{time.Now()}), 7)

	var stored string
	if err := db.QueryRow(`SELECT token_hash FROM sessions`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == key || stored != hashToken(key) {
		t.Fatalf("stored %q for key %q", stored, key)
	}
}

func TestSessionTimeout(t *testing.T) {
	db := openSessionDb(t)
	clock := &fakeClock{time.Now()}
	jar := newJar(db, clock)
	key := login(t, jar, 7)

	clock.t = clock.t.Add(SessionTimeout + time.Minute)
	assertSession(t, jar, key, 0)
	if n := jar.CleanupExpired(); n != 1 {
		t.Fatalf("CleanupExpired = %d, want 1", n)
	}
}

func TestSessionSlidingTimeout(t *testing.T) {
	db := openSessionDb(t)
	start := time.Now()
	clock := &fakeClock{start}
	jar := newJar(db, clock)
	key := login(t, jar, 7)

	clock.t = start.Add(20 * 24 * time.Hour)
	assertSession(t, jar, key, 7)

	clock.t = start.Add(45 * 24 * time.Hour)
	assertSession(t, jar, key, 7)
	if n := jar.CleanupExpired(); n != 0 {
		t.Fatalf("CleanupExpired = %d, want 0", n)
	}
}

func TestSessionRefreshAtMostDaily(t *testing.T) {
	db := openSessionDb(t)
	clock := &fakeClock{time.Now()}
	jar := newJar(db, clock)
	key := login(t, jar, 7)

	expires := func() int64 {
		var e int64
		if err := db.QueryRow(`SELECT expires FROM sessions`).Scan(&e); err != nil {
			t.Fatal(err)
		}
		return e
	}
	created := expires()

	clock.t = clock.t.Add(time.Hour)
	assertSession(t, jar, key, 7)
	if expires() != created {
		t.Fatal("session extended within the refresh interval")
	}

	clock.t = clock.t.Add(sessionRefreshInterval)
	assertSession(t, jar, key, 7)
	if expires() == created {
		t.Fatal("session not extended after the refresh interval")
	}
}

func TestDeleteSessionEndsAllSessionsOfUser(t *testing.T) {
	db := openSessionDb(t)
	jar := newJar(db, &fakeClock{time.Now()})
	phone, laptop, other := login(t, jar, 7), login(t, jar, 7), login(t, jar, 8)

	if err := jar.DeleteSession(7); err != nil {
		t.Fatal(err)
	}
	assertSession(t, jar, phone, 0)
	assertSession(t, jar, laptop, 0)
	assertSession(t, jar, other, 8)
}

func TestUserChangesEndSessions(t *testing.T) {
	db := openSessionDb(t)
	jar := newJar(db, &fakeClock{time.Now()})

	party, err := store.CreateParty(db)
	if err != nil {
		t.Fatal(err)
	}
	newUser := func(name string) store.User {
		user, err := store.CreateUser(db, party.Id, name, "hash", "", store.DefaultUser)
		if err != nil {
			t.Fatal(err)
		}
		return user
	}
	renamed, changed, deleted := newUser("renamed"), newUser("changed"), newUser("deleted")
	renamedKey, changedKey, deletedKey := login(t, jar, renamed.Id), login(t, jar, changed.Id), login(t, jar, deleted.Id)

	if _, err := db.Exec(`UPDATE users SET name = 'other', password = password WHERE id = ?`, renamed.Id); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE users SET password = 'new' WHERE id = ?`, changed.Id); err != nil {
		t.Fatal(err)
	}
	if err := deleted.Delete(db); err != nil {
		t.Fatal(err)
	}

	assertSession(t, jar, renamedKey, renamed.Id)
	assertSession(t, jar, changedKey, 0)
	assertSession(t, jar, deletedKey, 0)
}

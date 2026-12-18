package components

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestPassword(t *testing.T) {
	hash, err := HashPassword("secret")
	if err != nil {
		t.Fatal(err)
	}
	if ok, rehash := CheckPassword(hash, "secret"); !ok || rehash {
		t.Errorf("bcrypt hash: ok=%v rehash=%v, want true false", ok, rehash)
	}
	if ok, _ := CheckPassword(hash, "wrong"); ok {
		t.Error("wrong password accepted")
	}
	if other, _ := HashPassword("secret"); other == hash {
		t.Error("same hash twice, salt missing")
	}

	sum := sha256.Sum256([]byte("secret"))
	legacy := hex.EncodeToString(sum[:])
	if ok, rehash := CheckPassword(legacy, "secret"); !ok || !rehash {
		t.Errorf("legacy hash: ok=%v rehash=%v, want true true", ok, rehash)
	}
	if ok, _ := CheckPassword(legacy, "wrong"); ok {
		t.Error("wrong password accepted for legacy hash")
	}

	if _, err := HashPassword(strings.Repeat("a", 73)); !errors.Is(err, bcrypt.ErrPasswordTooLong) {
		t.Errorf("73 byte password: err=%v, want ErrPasswordTooLong", err)
	}
}

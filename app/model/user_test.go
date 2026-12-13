package model

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestUserJSONHidesPasswordHash(t *testing.T) {
	user := User{Username: "test-user", PasswordHash: "test-password-hash"}
	data, err := json.Marshal(user)
	if err != nil {
		t.Fatal(err)
	}

	if bytes.Contains(data, []byte("password_hash")) || bytes.Contains(data, []byte(user.PasswordHash)) {
		t.Fatal("user JSON exposes a password hash")
	}
	if !bytes.Contains(data, []byte(user.Username)) {
		t.Fatal("user JSON omits the username")
	}
}

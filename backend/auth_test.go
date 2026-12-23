package main

import "testing"

func TestPasswordHashAndVerify(t *testing.T) {
	hash, err := hashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("hashPassword: %v", err)
	}
	if !verifyPassword("correct horse battery staple", hash) {
		t.Fatal("correct password did not verify")
	}
	if verifyPassword("wrong password", hash) {
		t.Fatal("wrong password verified")
	}
	if verifyPassword("correct horse battery staple", "not-a-hash") {
		t.Fatal("malformed hash verified")
	}
	// Two hashes of the same password must differ (random salt).
	other, err := hashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("hashPassword: %v", err)
	}
	if hash == other {
		t.Fatal("hashes identical; salt is not random")
	}
}

func TestSessionTokenHashing(t *testing.T) {
	token, tokenHash, err := newSessionToken()
	if err != nil {
		t.Fatalf("newSessionToken: %v", err)
	}
	if token == "" || tokenHash == "" || token == tokenHash {
		t.Fatal("token/hash not generated properly")
	}
	if hashToken(token) != tokenHash {
		t.Fatal("hashToken does not reproduce the stored hash")
	}
}

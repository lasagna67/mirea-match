package service

import "testing"

func TestPasswordHash(t *testing.T) {
	const password = "пример-пароля"
	first, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	second, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("password hashes share a salt")
	}
	if !matchesPassword(password, first) || matchesPassword("wrong-password", first) || matchesPassword(password, "") {
		t.Fatal("unexpected password verification result")
	}
}

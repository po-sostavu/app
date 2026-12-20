package command

import "testing"

func TestSessionAndFingerprint(t *testing.T) {
	a, b := NewSession(), NewSession()
	if v, err := ParseSession(a.CookieValue()); err != nil || v != a || a.Owner() == b.Owner() {
		t.Fatal("session round trip")
	}
	for _, bad := range []string{"", a.CookieValue() + "=", Session{}.CookieValue(), a.CookieValue()[:20]} {
		if _, err := ParseSession(bad); err == nil {
			t.Error("accepted invalid cookie")
		}
	}
	fp := a.Fingerprint([]byte("ab"), []byte("c"))
	if fp == a.Fingerprint([]byte("a"), []byte("bc")) || fp == b.Fingerprint([]byte("ab"), []byte("c")) {
		t.Fatal("ambiguous request")
	}
	if ValidKey("") || ValidKey("00000000-0000-0000-0000-000000000000") || !ValidKey("2d18a1c9-23c4-48b0-8bd5-c08fb4675e53") {
		t.Fatal("UUID v4")
	}
}

package handlers

import (
	"testing"
)

func TestRandomString_LengthAndCharset(t *testing.T) {
	s := randomString(16)
	if len(s) != 16 {
		t.Fatalf("want 16, got %d", len(s))
	}
	for _, r := range s {
		if r < 'a' || r > 'z' {
			t.Fatalf("expected [a-z], got %q", s)
		}
	}
}

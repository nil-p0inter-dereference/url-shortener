package security

import (
	"github.com/nil-p0inter-dereference/url-shortener/internal/entity"
	"testing"
	"time"
)

func TestCookieFunctions(t *testing.T) {
	uid := entity.UID("testuid")
	cookie := NewCookie(uid)
	if cookie.Name != "auth" {
		t.Fatalf("cookie name expected 'auth', got %s", cookie.Name)
	}
	if cookie.Value == "" {
		t.Fatal("cookie value is empty")
	}
	// Validate cookie
	gotUID, ok := ValidCookie(cookie)
	if !ok {
		t.Fatalf("ValidCookie returned false")
	}
	if gotUID != uid {
		t.Fatalf("ValidCookie returned UID %s, want %s", gotUID, uid)
	}

	// Tamper cookie
	cookie.Value = cookie.Value + "tamper"
	_, ok = ValidCookie(cookie)
	if ok {
		t.Fatalf("ValidCookie should return false for tampered cookie")
	}

	// Expiration
	if cookie.Expires.Before(time.Now()) {
		t.Fatalf("Cookie expiration is in the past")
	}
}

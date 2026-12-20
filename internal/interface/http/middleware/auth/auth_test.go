package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nil-p0inter-dereference/url-shortener/internal/entity"
	"github.com/nil-p0inter-dereference/url-shortener/internal/security"
)

// helper handler that writes the UID from the request context.
func uidHandler(w http.ResponseWriter, r *http.Request) {
	uid, _ := r.Context().Value(entity.UIDKey).(entity.UID)
	w.Write([]byte(uid))
}

func TestSessionCreatesCookieWhenNone(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	handler := Session(http.HandlerFunc(uidHandler))
	handler.ServeHTTP(rr, req)

	// The response should contain a Set-Cookie header.
	cookies := rr.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatalf("expected cookie to be set")
	}
	cookie := cookies[0]
	if cookie.Name != AuthCookieName {
		t.Fatalf("expected cookie name %s, got %s", AuthCookieName, cookie.Name)
	}
	// The body should contain the UID that was stored in the context.
	uid := entity.UID(rr.Body.String())
	if uid == "" {
		t.Fatalf("expected non‑empty UID in response body")
	}
}

func TestSessionRespectsValidCookie(t *testing.T) {
	uid := entity.UID("test-user")
	cookie := security.NewCookie(uid)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(cookie)
	rr := httptest.NewRecorder()
	handler := Session(http.HandlerFunc(uidHandler))
	handler.ServeHTTP(rr, req)

	// Body should match the UID from the cookie.
	got := entity.UID(rr.Body.String())
	if got != uid {
		t.Fatalf("expected UID %s, got %s", uid, got)
	}
}

func TestSessionGeneratesNewUIDWhenCookieTampered(t *testing.T) {
	uid := entity.UID("good-user")
	cookie := security.NewCookie(uid)
	// Tamper with the cookie value.
	cookie.Value = cookie.Value + "tamper"
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(cookie)
	rr := httptest.NewRecorder()
	handler := Session(http.HandlerFunc(uidHandler))
	handler.ServeHTTP(rr, req)

	// The returned UID should not equal the tampered one.
	got := entity.UID(rr.Body.String())
	if got == uid {
		t.Fatalf("expected new UID when cookie tampered")
	}
}

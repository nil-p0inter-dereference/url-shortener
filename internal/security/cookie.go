package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strings"
	"time"

	"github.com/nil-p0inter-dereference/url-shortener/config"
	"github.com/nil-p0inter-dereference/url-shortener/internal/entity"
)

func NewCookie(userID entity.UID) *http.Cookie {
	mac := hmac.New(sha256.New, []byte(config.SecretKey))
	mac.Write([]byte(userID))
	signature := mac.Sum(nil)
	encoded := base64.URLEncoding.EncodeToString([]byte(userID)) + "." + base64.URLEncoding.EncodeToString(signature)
	return &http.Cookie{
		Name:     "auth",
		Value:    encoded,
		Path:     "/",
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
	}
}

func ValidCookie(cookie *http.Cookie) (entity.UID, bool) {
	parts := strings.SplitN(cookie.Value, ".", 2)
	if len(parts) != 2 {
		return "", false
	}
	uidBytes, err := base64.URLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", false
	}
	sigBytes, err := base64.URLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", false
	}
	mac := hmac.New(sha256.New, []byte(config.SecretKey))
	mac.Write([]byte(string(uidBytes)))
	expectedMAC := mac.Sum(nil)
	if hmac.Equal(sigBytes, expectedMAC) {
		return entity.UID(string(uidBytes)), true
	}
	return "", false
}

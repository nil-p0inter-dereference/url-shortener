package auth

import (
	"context"
	"net/http"

	"github.com/nil-p0inter-dereference/url-shortener/internal/entity"
	"github.com/nil-p0inter-dereference/url-shortener/internal/security"
)

const AuthCookieName = "auth"

func Session(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origCtx := r.Context()
		var userID entity.UID
		cookie, err := r.Cookie(AuthCookieName)
		if err != nil {
			userID = entity.NewUID()
			cookie = security.NewCookie(userID)
			http.SetCookie(w, cookie)
		} else {
			var valid bool
			userID, valid = security.ValidCookie(cookie)
			if !valid {
				userID = entity.NewUID()
				cookie = security.NewCookie(userID)
				http.SetCookie(w, cookie)
			}
		}
		ctx := context.WithValue(origCtx, entity.UIDKey, userID)
		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}

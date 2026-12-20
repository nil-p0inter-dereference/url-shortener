package entity

import (
	"crypto/rand"
	"encoding/base64"
)

type UID string

type ctxKey string

const (
	UIDlen        = 16
	UIDKey ctxKey = "userID"
)

func NewUID() UID {
	b := make([]byte, UIDlen)
	_, err := rand.Read(b)
	if err != nil {
		panic(err)
	}
	uid := base64.URLEncoding.EncodeToString(b)
	return UID(uid)
}

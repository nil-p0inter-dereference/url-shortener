package entity

import (
	"encoding/base64"

	"github.com/nil-p0inter-dereference/url-shortener/internal/adapter/macer"
)

type IDValidator func(id ID) (rawID []byte, err error)

func ValidID(id ID) ([]byte, error) {
	raw, err := base64.RawURLEncoding.DecodeString(string(id))
	if err != nil {
		return nil, BadRequest{err}
	}
	if len(raw) != macer.MACLen {
		err = ErrUnknownID
	}
	return raw, err
}

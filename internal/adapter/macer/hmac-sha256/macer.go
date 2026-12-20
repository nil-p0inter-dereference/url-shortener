package hmacsha256

import (
	"crypto/hmac"
	"crypto/sha256"
	"hash"

	"github.com/nil-p0inter-dereference/url-shortener/internal/adapter/macer"
)

type MACer struct {
	mac hash.Hash
}

func New(key []byte, longURL string) macer.MACer {
	mac := hmac.New(sha256.New, key)
	if _, err := mac.Write([]byte(longURL)); err != nil {
		panic(err)
	}
	return &MACer{mac}
}

func (m *MACer) Next() (raw []byte) {
	if _, err := m.mac.Write([]byte{0}); err != nil {
		panic(err)
	}
	return m.mac.Sum(nil)[:macer.MACLen]
}

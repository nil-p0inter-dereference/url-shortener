package sha3

import (
	"io"

	"github.com/nil-p0inter-dereference/url-shortener/internal/adapter/macer"
	"golang.org/x/crypto/sha3"
)

type MACer struct {
	mac sha3.ShakeHash
}

func New(key []byte, longURL string) macer.MACer {
	mac := sha3.NewShake128()
	if _, err := mac.Write(append(key, []byte(longURL)...)); err != nil {
		panic(err)
	}
	return &MACer{mac}
}

func (m *MACer) Next() (raw []byte) {
	if _, err := m.mac.Write([]byte{0}); err != nil {
		panic(err)
	}
	raw = make([]byte, macer.MACLen)
	_, err := io.ReadFull(m.mac, raw)
	if err != nil {
		panic(err)
	}
	return raw
}

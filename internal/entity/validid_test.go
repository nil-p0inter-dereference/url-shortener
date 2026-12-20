package entity

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"io"
	"testing"
	"testing/quick"

	"github.com/nil-p0inter-dereference/url-shortener/internal/adapter/macer"
)

func TestVariousLen(t *testing.T) {
	f := func(l uint8) bool {
		if l == macer.MACLen {
			return true
		}
		buf := make([]byte, l)
		id := ID(base64.RawURLEncoding.EncodeToString(buf))
		_, err := ValidID(id)
		return err == ErrUnknownID
	}
	if err := quick.Check(f, nil); err != nil {
		t.Error(err)
	}
}

func TestInvalidB64(t *testing.T) {
	f := func(raw [macer.MACLen]byte) bool {
		id := string(raw[:])
		_, err := base64.RawURLEncoding.DecodeString(id)
		if err == nil {
			return true
		}
		_, err = ValidID(ID(id))
		if err == ErrUnknownID || err == nil {
			return false
		}
		return true
	}
	if err := quick.Check(f, nil); err != nil {
		t.Error(err)
	}
}

func TestValidB64(t *testing.T) {
	raw := make([]byte, macer.MACLen)
	if _, err := io.ReadFull(rand.Reader, raw); err != nil {
		panic(err)
	}
	id := base64.RawURLEncoding.EncodeToString(raw)
	got, err := ValidID(ID(id))
	if err != nil {
		t.FailNow()
	}
	if !bytes.Equal(got, raw) {
		t.FailNow()
	}
}

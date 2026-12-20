package mem

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/nil-p0inter-dereference/url-shortener/internal/adapter/macer"
	hmacsha256 "github.com/nil-p0inter-dereference/url-shortener/internal/adapter/macer/hmac-sha256"
	"github.com/nil-p0inter-dereference/url-shortener/internal/entity"
	"github.com/nil-p0inter-dereference/url-shortener/internal/utils"
)

func TestSaveMaxCollisionsReached(t *testing.T) {
	s := New(hmacsha256.New)
	longURL := "whatever"
	uid := entity.UID("dummy-uid")
	if s.db[uid] == nil {
		s.db[uid] = make(map[entity.ID]URLInfo)
	}
	m := hmacsha256.New(s.key, longURL)
	for i := 0; i < macer.MaxCollisions; i++ {
		id := entity.ID(base64.RawURLEncoding.EncodeToString([]byte(m.Next())))
		s.db[uid][id] = URLInfo{"whatever-value", false}
	}
	var paniced bool
	func() {
		defer func() {
			x := recover()
			if x != nil {
				paniced = true
			}
		}()
		var ctx context.Context
		s.Save(ctx, uid, longURL)
	}()
	if !paniced {
		t.FailNow()
	}
}

func TestSaveWithoutCollisions(t *testing.T) {
	s := New(hmacsha256.New)
	longURL := utils.RandString()
	uid := entity.UID("dummy-uid")
	var ctx context.Context
	id0, err := s.Save(ctx, uid, longURL)
	if err != nil {
		t.FailNow()
	}
	id1, err := s.Save(ctx, uid, longURL)
	if err != nil {
		t.FailNow()
	}
	if id0 != id1 {
		t.FailNow()
	}
}

func TestSaveWithCollisions(t *testing.T) {
	s := New(hmacsha256.New)
	longURL := utils.RandString()
	uid := entity.UID("dummy-uid")
	if s.db[uid] == nil {
		s.db[uid] = make(map[entity.ID]URLInfo)
	}
	id0Raw := hmacsha256.New([]byte("whatever"), longURL).Next()
	id0 := entity.ID(id0Raw)
	s.db[uid][id0] = URLInfo{longURL + "something-new", false}
	var ctx context.Context
	id1, err := s.Save(ctx, uid, longURL)
	if err != nil {
		t.FailNow()
	}
	if id0 == entity.ID(id1) {
		t.FailNow()
	}
	if len(s.db[uid]) != 2 {
		t.FailNow()
	}
}

func TestLoadInvalidID(t *testing.T) {
	s := New(hmacsha256.New)
	randerr := errors.New(utils.RandString())
	var gotID entity.ID
	s.idValidator = func(id entity.ID) (rawID []byte, err error) {
		gotID = id
		return nil, randerr
	}
	id := entity.ID(utils.RandString())
	var ctx context.Context
	_, err := s.Load(ctx, id)
	if err != randerr {
		t.FailNow()
	}
	if gotID != id {
		t.FailNow()
	}
}

func TestLoadNonexistent(t *testing.T) {
	s := New(hmacsha256.New)
	if s.direct == nil {
		s.direct = make(map[entity.ID]URLInfo)
	}
	s.idValidator = func(id entity.ID) (rawID []byte, err error) {
		return []byte("some-id"), nil
	}
	s.direct[entity.ID(utils.RandString())] = URLInfo{"whatever", false}
	var ctx context.Context
	_, err := s.Load(ctx, "unexistent-id")
	if err != entity.ErrUnknownID {
		t.FailNow()
	}
}

func TestLoadExistent(t *testing.T) {
	s := New(hmacsha256.New)
	id := entity.ID(utils.RandString())
	if s.direct == nil {
		s.direct = make(map[entity.ID]URLInfo)
	}
	longURL := utils.RandString()
	s.idValidator = func(id entity.ID) (rawID []byte, err error) {
		return []byte(id), nil
	}
	s.direct[entity.ID(id)] = URLInfo{longURL, false}
	var ctx context.Context
	gotLongURL, err := s.Load(ctx, id)
	if err != nil {
		t.FailNow()
	}
	if gotLongURL != longURL {
		t.FailNow()
	}
}

func TestNew(t *testing.T) {
	s := New(hmacsha256.New)
	if len(s.key) != macer.MACKeyLen {
		t.FailNow()
	}
	if bytes.Equal(s.key, bytes.Repeat([]byte{0}, macer.MACKeyLen)) {
		t.FailNow()
	}
	if s.idValidator == nil {
		t.FailNow()
	}
}

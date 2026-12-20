package mem

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"io"
	"sync"

	"github.com/nil-p0inter-dereference/url-shortener/internal/adapter/macer"
	"github.com/nil-p0inter-dereference/url-shortener/internal/entity"
)

// Storage that uses a transient key to calculate ID and stores everything in memory
type Storage struct {
	newMACer    macer.NewMACer
	key         []byte
	db          map[entity.UID]map[entity.ID]URLInfo
	direct      map[entity.ID]URLInfo
	idValidator entity.IDValidator
	sync.Mutex
}

type URLInfo struct {
	LongURL string
	Deleted bool
}

func (s *Storage) Save(_ context.Context, uid entity.UID, longURL string) (entity.ID, error) {
	m := s.newMACer(s.key, longURL)
	s.Lock()
	defer s.Unlock()
	if s.db[uid] == nil {
		s.db[uid] = make(map[entity.ID]URLInfo)
	}
	for i := 0; i < macer.MaxCollisions; i++ {
		id := entity.ID(base64.RawURLEncoding.EncodeToString([]byte(m.Next()))) // Here type conversion is required due to key typing in s.db
		if urlInfo, exists := s.db[uid][id]; exists {
			if urlInfo.LongURL == longURL && !urlInfo.Deleted {
				return id, nil
			}
			continue
		}
		newURLInfo := URLInfo{LongURL: longURL, Deleted: false}
		s.db[uid][id] = newURLInfo
		s.direct[id] = newURLInfo
		return id, nil
	}
	panic("max collisions reached")
}

func (s *Storage) Load(_ context.Context, id entity.ID) (string, error) {
	s.Lock()
	defer s.Unlock()
	_, err := s.idValidator(id)
	if err != nil {
		return "", err
	}
	urlInfo, ok := s.direct[id]
	if ok && !urlInfo.Deleted {
		return urlInfo.LongURL, nil
	}
	return "", entity.ErrUnknownID
}

func (s *Storage) GetHistory(_ context.Context, uid entity.UID) ([]entity.History, error) {
	s.Lock()
	defer s.Unlock()
	if urlsMap, exists := s.db[uid]; exists {
		var urls []entity.History
		for shortURL, urlInfo := range urlsMap {
			if !urlInfo.Deleted {
				historyItem := entity.History{
					ShortURL:    shortURL,
					OriginalURL: urlInfo.LongURL,
				}
				urls = append(urls, historyItem)
			}
		}
		return urls, nil
	}
	return nil, entity.ErrUnknownUID
}

func (s *Storage) Delete(_ context.Context, uid entity.UID, urls []entity.ID) error {
	s.Lock()
	defer s.Unlock()
	if urlsMap, exists := s.db[uid]; exists {
		for _, urlID := range urls {
			if urlInfo, exists := urlsMap[urlID]; exists {
				urlInfo.Deleted = true
				urlsMap[urlID] = urlInfo
				s.direct[urlID] = urlInfo
			}
		}
		return nil
	}
	return entity.ErrUnknownUID
}

func (s *Storage) IsGone(_ context.Context, id entity.ID) (bool, error) {
	s.Lock()
	defer s.Unlock()
	if urlInfo, exists := s.direct[id]; exists {
		return urlInfo.Deleted, nil
	}
	return true, nil
}

func New(m macer.NewMACer) *Storage {
	storage := Storage{
		newMACer:    m,
		key:         make([]byte, macer.MACKeyLen),
		db:          make(map[entity.UID]map[entity.ID]URLInfo),
		direct:      make(map[entity.ID]URLInfo),
		idValidator: entity.ValidID,
	}
	if _, err := io.ReadFull(rand.Reader, storage.key); err != nil {
		panic(err)
	}
	return &storage
}

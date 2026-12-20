package file

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path"
	"strings"
	"sync"

	"github.com/nil-p0inter-dereference/url-shortener/internal/adapter/macer"
	"github.com/nil-p0inter-dereference/url-shortener/internal/entity"
)

const (
	ActiveURL  = "active"
	DeletedURL = "deleted"
)

type Storage struct {
	newMACer macer.NewMACer
	key      []byte
	filePath string
	keyPath  string
	mu       sync.RWMutex
}

func (s *Storage) Save(_ context.Context, uid entity.UID, longURL string) (entity.ID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check for an existing active URL before creating a new identifier.
	fd, err := os.Open(s.filePath)
	if err == nil {
		scanner := bufio.NewScanner(fd)
		for scanner.Scan() {
			parts := strings.SplitN(scanner.Text(), "\t", 4)
			if len(parts) == 4 && parts[0] == string(uid) &&
				parts[2] == longURL && parts[3] != DeletedURL {
				_ = fd.Close()
				return entity.ID(parts[1]), nil
			}
		}
		if scanErr := scanner.Err(); scanErr != nil {
			_ = fd.Close()
			return "", scanErr
		}
		if err := fd.Close(); err != nil {
			return "", err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}

	m := s.newMACer(s.key, longURL)
	for i := 0; i < macer.MaxCollisions; i++ {
		id := base64.RawURLEncoding.EncodeToString(m.Next())
		// A collision with another URL must not create a duplicate short ID.
		if exists, err := s.shortIDExists(id); err != nil {
			return "", err
		} else if exists {
			continue
		}
		fd, err := os.OpenFile(s.filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
		if err != nil {
			return "", err
		}
		if _, err = fd.WriteString(string(uid) + "\t" + id + "\t" + longURL + "\t" + ActiveURL + "\n"); err != nil {
			_ = fd.Close()
			return "", err
		}
		if err = fd.Sync(); err != nil {
			_ = fd.Close()
			return "", err
		}
		if err = fd.Close(); err != nil {
			return "", err
		}
		return entity.ID(id), nil
	}
	return "", errors.New("maximum short URL collisions reached")
}

func (s *Storage) shortIDExists(id string) (bool, error) {
	fd, err := os.Open(s.filePath)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer fd.Close()
	scanner := bufio.NewScanner(fd)
	for scanner.Scan() {
		parts := strings.SplitN(scanner.Text(), "\t", 4)
		if len(parts) == 4 && parts[1] == id {
			return true, nil
		}
	}
	return false, scanner.Err()
}

func (s *Storage) Load(_ context.Context, shortURL entity.ID) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	fd, err := os.Open(s.filePath)
	if err != nil {
		return "", err
	}
	defer fd.Close()
	var longURL string
	scanner := bufio.NewScanner(fd)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, "\t", 4)
		if len(parts) != 4 {
			continue
		}
		if parts[1] == string(shortURL) && parts[3] != DeletedURL {
			longURL = parts[2]
			break
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	if longURL == "" {
		return "", entity.ErrUnknownID
	}

	return longURL, nil
}

func (s *Storage) GetHistory(_ context.Context, uid entity.UID) ([]entity.History, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var userHistory []entity.History
	fd, err := os.Open(s.filePath)
	if err != nil {
		return nil, err
	}
	defer fd.Close()
	scanner := bufio.NewScanner(fd)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, "\t", 4)
		if len(parts) != 4 {
			continue
		}
		if parts[0] == string(uid) && parts[3] != DeletedURL {
			shortURL := parts[1]
			if !hasShortURL(userHistory, shortURL) {
				history := entity.History{
					ShortURL:    entity.ID(shortURL),
					OriginalURL: parts[2],
				}
				userHistory = append(userHistory, history)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if userHistory == nil {
		return nil, entity.ErrUnknownUID
	}
	return userHistory, nil
}

func (s *Storage) Delete(_ context.Context, uid entity.UID, urls []entity.ID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	fd, err := os.Open(s.filePath)
	if err != nil {
		return err
	}
	defer fd.Close()
	modified := false
	output := ""
	scanner := bufio.NewScanner(fd)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, "\t", 4)
		if len(parts) != 4 {
			continue
		}
		for _, url := range urls {
			if parts[0] == string(uid) && parts[1] == string(url) {
				parts[3] = DeletedURL
				modified = true
				break
			}
		}
		output += strings.Join(parts, "\t") + "\n"
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if modified {
		if err := os.WriteFile(s.filePath, []byte(output), 0600); err != nil {
			return err
		}
	}

	return nil
}

func (s *Storage) IsGone(_ context.Context, id entity.ID) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	fd, err := os.Open(s.filePath)
	if err != nil {
		return false, err
	}
	defer fd.Close()
	scanner := bufio.NewScanner(fd)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, "\t", 4)
		if len(parts) != 4 {
			continue
		}
		if parts[1] == string(id) && parts[3] == DeletedURL {
			return true, nil
		}
	}
	return false, nil
}

func hasShortURL(userHistory []entity.History, shortURL string) bool {
	for _, h := range userHistory {
		if string(h.ShortURL) == string(shortURL) {
			return true
		}
	}
	return false
}

func New(m macer.NewMACer, filePath string) *Storage {
	storage := Storage{
		newMACer: m,
		filePath: filePath,
		keyPath:  path.Join(path.Dir(filePath), "key"),
	}
	key, err := loadOrCreateKey(storage.keyPath)
	if err != nil {
		panic(err)
	}
	storage.key = key
	return &storage
}

func loadOrCreateKey(keyPath string) ([]byte, error) {
	key, err := os.ReadFile(keyPath)
	if err == nil {
		if len(key) != macer.MACKeyLen {
			return nil, errors.New("invalid MAC key length in " + keyPath)
		}
		return key, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	key = make([]byte, macer.MACKeyLen)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	// O_EXCL prevents two concurrently starting processes from overwriting
	// each other's persistent key.
	f, err := os.OpenFile(keyPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, os.ErrExist) {
		key, err = os.ReadFile(keyPath)
		if err == nil && len(key) != macer.MACKeyLen {
			err = errors.New("invalid MAC key length in " + keyPath)
		}
		return key, err
	}
	if err != nil {
		return nil, err
	}
	if _, err = f.Write(key); err != nil {
		_ = f.Close()
		return nil, err
	}
	if err = f.Sync(); err != nil {
		_ = f.Close()
		return nil, err
	}
	if err = f.Close(); err != nil {
		return nil, err
	}
	return key, nil
}

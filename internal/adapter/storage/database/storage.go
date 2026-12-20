package database

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"io"

	"github.com/lib/pq"
	"github.com/nil-p0inter-dereference/url-shortener/internal/adapter/macer"
	"github.com/nil-p0inter-dereference/url-shortener/internal/entity"
)

const uniqueViolation = "23505"

type Storage struct {
	newMACer macer.NewMACer
	key      []byte
	db       *sql.DB
}

func (s *Storage) Save(ctx context.Context, uid entity.UID, longURL string) (entity.ID, error) {
	m := s.newMACer(s.key, longURL)
	for i := 0; i < macer.MaxCollisions; i++ {
		shortURL := base64.RawURLEncoding.EncodeToString(m.Next())
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return "", err
		}
		var userID int
		err = tx.QueryRowContext(ctx, "SELECT id FROM users WHERE uid = $1", uid).Scan(&userID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				_, err = tx.ExecContext(ctx, "INSERT INTO users (uid) VALUES ($1)", uid)
				if err != nil {
					tx.Rollback()
					return "", err
				}
				err = tx.QueryRowContext(ctx, "SELECT id FROM users WHERE uid = $1", uid).Scan(&userID)
				if err != nil {
					tx.Rollback()
					return "", err
				}
			} else {
				tx.Rollback()
				return "", err
			}
		}
		var urlID int
		err = tx.QueryRowContext(ctx, "INSERT INTO urls (short_url, long_url) VALUES ($1, $2) RETURNING id", shortURL, longURL).Scan(&urlID)
		if err != nil {
			tx.Rollback()
			var pqError *pq.Error
			if errors.As(err, &pqError) && pqError.Code == uniqueViolation {
				return entity.ID(shortURL), entity.ErrConflict{Err: errors.New(shortURL)}
			}
			continue
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO url_to_user (user_id, urls_id) VALUES ($1, $2)", userID, urlID)
		if err != nil {
			tx.Rollback()
			return "", err
		}
		if err := tx.Commit(); err != nil {
			return "", err
		}
		return entity.ID(shortURL), nil
	}
	panic("max collisions reached")
}

func (s *Storage) Load(ctx context.Context, id entity.ID) (string, error) {
	var longURL string
	err := s.db.QueryRowContext(ctx, "SELECT long_url FROM urls WHERE short_url = $1 AND deleted IS NULL", id).Scan(&longURL)
	if err != nil {
		return "", err
	}
	return longURL, nil
}

func (s *Storage) GetHistory(ctx context.Context, uid entity.UID) ([]entity.History, error) {
	const query = `
    SELECT short_url, long_url
    FROM urls
    JOIN url_to_user ON urls.id = url_to_user.urls_id
    JOIN users ON users.id = url_to_user.user_id
    WHERE uid = $1 AND urls.deleted IS NULL
    `
	rows, err := s.db.QueryContext(ctx, query, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var urls []entity.History
	for rows.Next() {
		var uh entity.History
		if err := rows.Scan(&uh.ShortURL, &uh.OriginalURL); err != nil {
			return nil, err
		}
		urls = append(urls, uh)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return urls, nil
}

func (s *Storage) Delete(ctx context.Context, uid entity.UID, urls []entity.ID) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, `
        UPDATE urls
        SET deleted = NOW()
        WHERE id = (
            SELECT urls.id
            FROM urls
            JOIN url_to_user ON urls.id = url_to_user.urls_id
            JOIN users ON url_to_user.user_id = users.id
            WHERE users.uid = $1 AND urls.short_url = $2
        )
    `)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer stmt.Close()
	for _, urlID := range urls {
		_, err = stmt.ExecContext(ctx, uid, urlID)
		if err != nil {
			tx.Rollback()
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func (s *Storage) IsGone(ctx context.Context, id entity.ID) (bool, error) {
	var gone bool
	err := s.db.QueryRowContext(ctx, "SELECT (deleted IS NOT NULL) FROM urls WHERE short_url = $1", id).Scan(&gone)
	if err != nil {
		return false, err
	}
	return gone, nil
}

func New(m macer.NewMACer, db *sql.DB) *Storage {
	storage := Storage{newMACer: m, db: db}
	if err := db.QueryRow(`SELECT mac_key FROM shortener_keys WHERE id = 1`).Scan(&storage.key); err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			panic(err)
		}
		key := make([]byte, macer.MACKeyLen)
		if _, err := io.ReadFull(rand.Reader, key); err != nil {
			panic(err)
		}
		// If multiple instances start simultaneously, only one key is inserted.
		if _, err := db.Exec(`INSERT INTO shortener_keys (id, mac_key) VALUES (1, $1) ON CONFLICT (id) DO NOTHING`, key); err != nil {
			panic(err)
		}
		if err := db.QueryRow(`SELECT mac_key FROM shortener_keys WHERE id = 1`).Scan(&storage.key); err != nil {
			panic(err)
		}
	}
	if len(storage.key) != macer.MACKeyLen {
		panic("invalid persisted MAC key length")
	}
	return &storage
}

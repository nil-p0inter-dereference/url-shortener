package storage

import (
	"context"
	"github.com/nil-p0inter-dereference/url-shortener/internal/entity"
)

type Storage interface {
	Save(ctx context.Context, uid entity.UID, longURL string) (entity.ID, error)
	Load(ctx context.Context, id entity.ID) (string, error)
	GetHistory(ctx context.Context, uid entity.UID) ([]entity.History, error)
	Delete(ctx context.Context, uid entity.UID, urls []entity.ID) error
	IsGone(ctx context.Context, id entity.ID) (bool, error)
}

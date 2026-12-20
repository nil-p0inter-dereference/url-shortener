package usecase

import (
	"context"
	"log"

	"github.com/nil-p0inter-dereference/url-shortener/internal/adapter/storage"
	"github.com/nil-p0inter-dereference/url-shortener/internal/entity"
)

const BufSize = 10

type EraseTask struct {
	UID  entity.UID
	Urls []entity.ID
}

type ShortenerService struct {
	st         storage.Storage
	EraseTasks chan EraseTask
}

func NewShortenerService(st storage.Storage) *ShortenerService {
	return &ShortenerService{st: st, EraseTasks: Eraser(st)}
}

func (s *ShortenerService) Shorten(ctx context.Context, uid entity.UID, url string) (entity.ID, error) {
	return s.st.Save(ctx, uid, url)
}

func (s *ShortenerService) Enlarge(ctx context.Context, id entity.ID) (string, error) {
	return s.st.Load(ctx, id)
}

func (s *ShortenerService) GetHistory(ctx context.Context, uid entity.UID) ([]entity.History, error) {
	return s.st.GetHistory(ctx, uid)
}

func (s *ShortenerService) IsGone(ctx context.Context, id entity.ID) (bool, error) {
	return s.st.IsGone(ctx, id)
}

func Eraser(st storage.Storage) chan EraseTask {
	tasks := make(chan EraseTask, BufSize)
	go func() {
		for task := range tasks {
			newCtx, cancel := context.WithCancel(context.Background())
			err := st.Delete(newCtx, task.UID, task.Urls)
			if err != nil {
				log.Println("Error deleting:", err)
			}
			cancel()
		}
	}()
	return tasks
}

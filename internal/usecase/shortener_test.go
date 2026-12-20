package usecase

import (
	"testing"
	"time"

	hmacsha256 "github.com/nil-p0inter-dereference/url-shortener/internal/adapter/macer/hmac-sha256"
	"github.com/nil-p0inter-dereference/url-shortener/internal/adapter/storage/mem"
	"github.com/nil-p0inter-dereference/url-shortener/internal/entity"
)

// helper to create a new service with in‑memory storage
func newTestService() *ShortenerService {
	st := mem.New(hmacsha256.New)
	return NewShortenerService(st)
}

func TestShortenerService_Shorten_SameURLSameUID_ReturnSameID(t *testing.T) {
	svc := newTestService()
	uid := entity.NewUID()
	url := "https://example.com"
	id1, err := svc.Shorten(nil, uid, url)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	id2, err := svc.Shorten(nil, uid, url)
	if err != nil {
		t.Fatalf("unexpected error second call: %v", err)
	}
	if id1 != id2 {
		t.Fatalf("expected same ID for same URL and UID, got %s and %s", id1, id2)
	}
}

func TestShortenerService_Shorten_DifferentURL_ReturnDifferentID(t *testing.T) {
	svc := newTestService()
	uid := entity.NewUID()
	url1 := "https://example.com/a"
	url2 := "https://example.com/b"
	id1, err := svc.Shorten(nil, uid, url1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	id2, err := svc.Shorten(nil, uid, url2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id1 == id2 {
		t.Fatalf("expected different IDs for different URLs, got same %s", id1)
	}
}

func TestShortenerService_Enlarge_ReturnURL(t *testing.T) {
	svc := newTestService()
	uid := entity.NewUID()
	long := "https://example.com/path"
	id, err := svc.Shorten(nil, uid, long)
	if err != nil {
		t.Fatalf("Shorten error: %v", err)
	}
	got, err := svc.Enlarge(nil, id)
	if err != nil {
		t.Fatalf("Enlarge error: %v", err)
	}
	if got != long {
		t.Fatalf("expected %s, got %s", long, got)
	}
}

func TestShortenerService_GetHistory(t *testing.T) {
	svc := newTestService()
	uid := entity.NewUID()
	urls := []string{"https://a.com", "https://b.com"}
	ids := make([]entity.ID, len(urls))
	for i, u := range urls {
		id, err := svc.Shorten(nil, uid, u)
		if err != nil {
			t.Fatalf("Shorten error: %v", err)
		}
		ids[i] = id
	}
	history, err := svc.GetHistory(nil, uid)
	if err != nil {
		t.Fatalf("GetHistory error: %v", err)
	}
	if len(history) != 2 {
		t.Fatalf("expected 2 history items, got %d", len(history))
	}
	// verify mapping
	for _, item := range history {
		if item.ShortURL != ids[0] && item.ShortURL != ids[1] {
			t.Fatalf("unexpected shortURL %s in history", item.ShortURL)
		}
	}
}

func TestShortenerService_IsGoneFalseThenTrue(t *testing.T) {
	svc := newTestService()
	uid := entity.NewUID()
	id, err := svc.Shorten(nil, uid, "https://example.com")
	if err != nil {
		t.Fatalf("Shorten error: %v", err)
	}
	gone, err := svc.IsGone(nil, id)
	if err != nil {
		t.Fatalf("IsGone error: %v", err)
	}
	if gone {
		t.Fatalf("expected not gone after creation")
	}
	// delete via service directly (not using eraser channel for simplicity)
	err = svc.st.Delete(nil, uid, []entity.ID{id})
	if err != nil {
		t.Fatalf("Delete error: %v", err)
	}
	gone, err = svc.IsGone(nil, id)
	if err != nil {
		t.Fatalf("IsGone error: %v", err)
	}
	if !gone {
		t.Fatalf("expected gone after deletion")
	}
}

func TestShortenerService_EraserChannel(t *testing.T) {
	svc := newTestService()
	uid := entity.NewUID()
	id, err := svc.Shorten(nil, uid, "https://example.com")
	if err != nil {
		t.Fatalf("Shorten error: %v", err)
	}
	task := EraseTask{UID: uid, Urls: []entity.ID{id}}
	svc.EraseTasks <- task
	// wait until deletion propagates
	timeout := time.After(200 * time.Millisecond)
	tick := time.Tick(10 * time.Millisecond)
	for {
		select {
		case <-timeout:
			t.Fatalf("timeout waiting for eraser to delete URL")
		case <-tick:
			gone, err := svc.IsGone(nil, id)
			if err != nil {
				t.Fatalf("IsGone error: %v", err)
			}
			if gone {
				return
			}
		}
	}
}

func TestShortenerService_LoadUnknownID_ReturnError(t *testing.T) {
	svc := newTestService()
	_, err := svc.Enlarge(nil, entity.ID("unknown-id"))
	if err == nil {
		t.Fatalf("expected error for unknown id")
	}
}

func TestShortenerService_GetHistoryUnknownUID_ReturnError(t *testing.T) {
	svc := newTestService()
	_, err := svc.GetHistory(nil, entity.UID("unknown-uid"))
	if err == nil {
		t.Fatalf("expected error for unknown uid")
	}
}

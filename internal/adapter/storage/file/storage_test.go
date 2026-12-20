package file

import (
	"os"
	"path/filepath"
	"testing"

	hmacsha256 "github.com/nil-p0inter-dereference/url-shortener/internal/adapter/macer/hmac-sha256"
	"github.com/nil-p0inter-dereference/url-shortener/internal/entity"
)

func TestFileStorageBasicOperations(t *testing.T) {
	dir := os.TempDir()
	filePath := filepath.Join(dir, "shortener_test.txt")
	os.RemoveAll(filePath) // clean up before test

	st := New(hmacsha256.New, filePath)
	uid := entity.NewUID()
	longURL := "https://example.com"

	// Save should create a new ID.
	id, err := st.Save(nil, uid, longURL)
	if err != nil {
		t.Fatalf("Save error: %v", err)
	}
	if id == "" {
		t.Fatalf("expected non‑empty ID")
	}

	// Loading should return the same URL.
	loaded, err := st.Load(nil, id)
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	if loaded != longURL {
		t.Fatalf("expected %q, got %q", longURL, loaded)
	}

	// GetHistory should contain the ID.
	history, err := st.GetHistory(nil, uid)
	if err != nil {
		t.Fatalf("GetHistory error: %v", err)
	}
	if len(history) == 0 {
		t.Fatalf("expected history entry")
	}

	// Delete and verify IsGone.
	if err := st.Delete(nil, uid, []entity.ID{id}); err != nil {
		t.Fatalf("Delete error: %v", err)
	}
	gone, err := st.IsGone(nil, id)
	if err != nil {
		t.Fatalf("IsGone error: %v", err)
	}
	if !gone {
		t.Fatalf("expected ID to be marked as gone")
	}

	// Cleanup
	os.RemoveAll(filePath)
}

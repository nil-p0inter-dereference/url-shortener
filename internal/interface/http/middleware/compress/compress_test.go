package compress

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// handler that simply echoes the request body.
func echoHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := io.ReadAll(r.Body)
	w.Write(data)
}

func TestConsiderGZIPHandlesGzippedBody(t *testing.T) {
	// Prepare gzipped payload.
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	payload := []byte("compressed data")
	if _, err := gz.Write(payload); err != nil {
		t.Fatalf("write to gzip: %v", err)
	}
	gz.Close()

	req := httptest.NewRequest(http.MethodPost, "/", &buf)
	req.Header.Set("Content-Encoding", "gzip")
	rr := httptest.NewRecorder()

	handler := ConsiderGZIP(http.HandlerFunc(echoHandler))
	handler.ServeHTTP(rr, req)

	// Response should contain the original uncompressed data.
	if got := rr.Body.String(); got != string(payload) {
		t.Fatalf("expected body %q, got %q", payload, got)
	}
}

func TestConsiderGZIPPassesThroughIfNoEncoding(t *testing.T) {
	payload := []byte("plain data")
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBuffer(payload))
	rr := httptest.NewRecorder()
	handler := ConsiderGZIP(http.HandlerFunc(echoHandler))
	handler.ServeHTTP(rr, req)
	if got := rr.Body.String(); got != string(payload) {
		t.Fatalf("expected body %q, got %q", payload, got)
	}
}

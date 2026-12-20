package jsonapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nil-p0inter-dereference/url-shortener/internal/entity"
	"github.com/nil-p0inter-dereference/url-shortener/internal/usecase"
	"github.com/nil-p0inter-dereference/url-shortener/internal/utils"
)

type DummyStorage struct {
	do400      bool
	body       string
	err        string
	saveErr    error
	loadCalls  []string
	saveCalls  []string
	saveResult entity.ID
	db         map[entity.UID]map[entity.ID]string
	direct     map[entity.ID]string
	histories  map[entity.UID][]entity.History
}

func (storage *DummyStorage) Save(_ context.Context, uid entity.UID, longURL string) (entity.ID, error) {
	if storage.db == nil {
		storage.db = make(map[entity.UID]map[entity.ID]string)
	}
	if storage.db[uid] == nil {
		storage.db[uid] = make(map[entity.ID]string)
	}
	if storage.direct == nil {
		storage.direct = make(map[entity.ID]string)
	}
	storage.saveCalls = append(storage.saveCalls, string(uid))
	storage.saveCalls = append(storage.saveCalls, longURL)
	storage.db[uid][storage.saveResult] = longURL
	storage.direct[storage.saveResult] = longURL
	return storage.saveResult, storage.saveErr
}
func (storage *DummyStorage) Load(_ context.Context, id entity.ID) (string, error) {
	storage.loadCalls = append(storage.loadCalls, string(id))

	if storage.direct != nil && storage.direct[id] != "" {
		return storage.direct[id], nil
	}
	if storage.err == "" {
		return storage.body, nil
	}
	err := errors.New("error:" + storage.err)
	if storage.do400 {
		return "", entity.BadRequest{Err: err}
	}
	return "", err
}

func (storage *DummyStorage) GetHistory(_ context.Context, uid entity.UID) ([]entity.History, error) {
	if storage.histories == nil {
		storage.histories = make(map[entity.UID][]entity.History)
	}

	if history, exists := storage.histories[uid]; exists {
		return history, nil
	} else {
		if storage.err != "" {
			return nil, errors.New("error: " + storage.err)
		}
		return []entity.History{}, nil
	}
}

func (storage *DummyStorage) Delete(_ context.Context, uid entity.UID, urls []entity.ID) error {
	return nil
}

func (storage *DummyStorage) IsGone(_ context.Context, id entity.ID) (bool, error) {
	return false, nil
}

func TestBadRequest(t *testing.T) {
	s := API{}
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/shorten", nil)
	r.Header.Set("Content-Type", "application/json")
	s.HandlePost(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatal("not bad request")
	}
}

func TestInternalServerError(t *testing.T) {
	goodURL := "http://" + utils.RandString()
	s := API{
		Service: usecase.NewShortenerService(&DummyStorage{
			saveErr: errors.New("error"),
		}),
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/shorten", nil)
	r.Header.Set("Content-Type", "application/json")
	requestBody := map[string]string{"url": goodURL}
	requestBodyBytes, _ := json.Marshal(requestBody)
	r.Body = io.NopCloser(bytes.NewReader(requestBodyBytes))
	s.HandlePost(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatal("not internal server error")
	}
}

func TestPass(t *testing.T) {
	goodURL := "http://" + utils.RandString()
	goodID := utils.RandString()
	s := API{}
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/shorten", nil)
	r.Header.Set("Content-Type", "application/json")
	requestBody := map[string]string{"url": goodURL}
	requestBodyBytes, _ := json.Marshal(requestBody)
	r.Body = io.NopCloser(bytes.NewReader(requestBodyBytes))
	s.Service = usecase.NewShortenerService(&DummyStorage{
		saveResult: entity.ID(goodID),
	})
	s.HandlePost(w, r)
	if w.Code != http.StatusCreated {
		t.Fatal("not created")
	}
	expectedResultURL := s.URLPrefix + string(goodID)
	expectedResponseBody := fmt.Sprintf(`{"result":"%s"}`, expectedResultURL)
	if w.Body.String() != expectedResponseBody {
		t.Fatal("wrong body")
	}
}

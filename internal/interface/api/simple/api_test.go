package simpleapi

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"

	"strings"
	"testing"
	"testing/iotest"

	"github.com/gorilla/mux"
	"github.com/nil-p0inter-dereference/url-shortener/internal/entity"
	"github.com/nil-p0inter-dereference/url-shortener/internal/usecase"
	"github.com/nil-p0inter-dereference/url-shortener/internal/utils"
)

func TestInvalidMethod(t *testing.T) {
	s := API{}
	for _, method := range []string{
		http.MethodHead,
		http.MethodPut,
		http.MethodDelete,
		http.MethodConnect,
		http.MethodOptions,
		http.MethodTrace,
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, "/", nil)
		router := mux.NewRouter()
		router.HandleFunc("/", s.HandleGet).Methods(http.MethodGet)
		router.ServeHTTP(w, r)
		if w.Code != http.StatusMethodNotAllowed {
			t.FailNow()
		}
	}
}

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

func TestGetBadRequest(t *testing.T) {
	randerr := utils.RandString()
	s := API{
		Service: usecase.NewShortenerService(&DummyStorage{
			do400: true,
			err:   randerr,
		}),
	}
	w := httptest.NewRecorder()
	w.Body = new(bytes.Buffer)
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	router := mux.NewRouter()
	router.HandleFunc("/", s.HandleGet).Methods(http.MethodGet)
	router.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatal("not bad request")
	}
	if w.Body.String() != "error:"+randerr+"\n" {
		t.Fatal("wrong body", w.Body.String(), randerr)
	}
}

func TestGetInternalServerError(t *testing.T) {
	randerr := utils.RandString()
	s := API{
		Service: usecase.NewShortenerService(&DummyStorage{
			err: randerr,
		}),
	}
	w := httptest.NewRecorder()
	w.Body = new(bytes.Buffer)
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	router := mux.NewRouter()
	router.HandleFunc("/", s.HandleGet).Methods(http.MethodGet)
	router.ServeHTTP(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatal("not bad request")
	}
	if w.Body.String() != "oops!\n" {
		t.Fatal("wrong body", w.Body.String(), randerr)
	}
}

func TestGetRedirectPass(t *testing.T) {
	id := utils.RandString()
	location := "http://" + utils.RandString()
	storage := DummyStorage{body: location}
	s := API{Service: usecase.NewShortenerService(&storage)}
	w := httptest.NewRecorder()
	w.Body = new(bytes.Buffer)
	r := httptest.NewRequest(http.MethodGet, "/"+id, nil)
	router := mux.NewRouter()
	router.HandleFunc("/{id}", s.HandleGet).Methods(http.MethodGet)
	router.ServeHTTP(w, r)
	if w.Code != http.StatusTemporaryRedirect {
		t.Fatal("not redirected")
	}
	if w.Header().Get("Location") != location {
		t.Fatal("wrong location")
	}
	if len(storage.loadCalls) != 1 || storage.loadCalls[0] != id {
		t.Fatal("longURL did not pass to storage")
	}
}

func TestPostBadBody(t *testing.T) {
	s := API{}
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/", iotest.ErrReader(errors.New("error")))
	ctx := context.WithValue(r.Context(), entity.UIDKey, entity.UID("whatever"))
	r = r.WithContext(ctx)
	router := mux.NewRouter()
	router.HandleFunc("/", s.HandlePost).Methods(http.MethodPost)
	router.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatal("not bad request")
	}
}

func TestPostOnlyOnRoot(t *testing.T) {
	s := API{
		Service: usecase.NewShortenerService(&DummyStorage{
			saveErr: errors.New("error"),
		}),
	}
	w := httptest.NewRecorder()
	randPath := utils.RandString()
	r := httptest.NewRequest(http.MethodPost, "/"+randPath, strings.NewReader("http://example.com"))
	ctx := context.WithValue(r.Context(), entity.UIDKey, entity.UID("whatever"))
	r = r.WithContext(ctx)
	router := mux.NewRouter()
	router.HandleFunc("/{randPath}", s.HandlePost).Methods(http.MethodPost)
	router.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatal("not bad request")
	}
}

func TestPostBadURL(t *testing.T) {
	badURL := utils.RandString()
	s := API{}
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(badURL))
	ctx := context.WithValue(r.Context(), entity.UIDKey, entity.UID("whatever"))
	r = r.WithContext(ctx)
	router := mux.NewRouter()
	router.HandleFunc("/", s.HandlePost).Methods(http.MethodPost)
	router.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatal("not bad request")
	}
}

func TestPostWithStorageErr(t *testing.T) {
	goodURL := "http://" + utils.RandString()
	storage := DummyStorage{saveErr: errors.New("error")}
	s := API{Service: usecase.NewShortenerService(&storage)}
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(goodURL))
	ctx := context.WithValue(r.Context(), entity.UIDKey, entity.UID("whatever"))
	r = r.WithContext(ctx)
	router := mux.NewRouter()
	router.HandleFunc("/", s.HandlePost).Methods(http.MethodPost)
	router.ServeHTTP(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatal("not bad request")
	}
	if len(storage.saveCalls) != 2 || storage.saveCalls[1] != goodURL {
		t.Fatal("longURL did not pass to storage")
	}
}

func TestPostPass(t *testing.T) {
	goodURL := "http://" + utils.RandString()
	goodID := utils.RandString()
	storage := DummyStorage{saveResult: entity.ID(goodID)}
	s := API{
		URLPrefix: utils.RandString(),
		Service:   usecase.NewShortenerService(&storage),
	}
	w := httptest.NewRecorder()
	w.Body = new(bytes.Buffer)
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(goodURL))
	ctx := context.WithValue(r.Context(), entity.UIDKey, entity.UID("whatever"))
	r = r.WithContext(ctx)
	router := mux.NewRouter()
	router.HandleFunc("/", s.HandlePost).Methods(http.MethodPost)
	router.ServeHTTP(w, r)
	if w.Code != http.StatusCreated {
		t.Fatal("not created")
	}
	if len(storage.saveCalls) != 2 || storage.saveCalls[1] != goodURL {
		t.Fatal("longURL did not pass to storage")
	}
	if w.Body.String() != s.URLPrefix+goodID {
		t.Fatal("wrong body", w.Body.String(), goodID)
	}
	if w.Header().Get("Content-Type") != ContentTypeURIList {
		t.Fatal("wrong Content-Type")
	}
}

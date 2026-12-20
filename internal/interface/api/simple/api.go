package simpleapi

import (
	"bufio"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
	"github.com/nil-p0inter-dereference/url-shortener/internal/entity"
	"github.com/nil-p0inter-dereference/url-shortener/internal/interface/api"
	"github.com/nil-p0inter-dereference/url-shortener/internal/usecase"
)

const (
	ContentTypeURIList = "text/uri-list"
)

type API struct {
	URLPrefix string
	Service   *usecase.ShortenerService
}

func (s *API) HandlePost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, ok := ctx.Value(entity.UIDKey).(entity.UID)
	if !ok {
		log.Println("Unauthorized")
	}
	if r.URL.Path != "/" {
		http.Error(w, "bad path", http.StatusBadRequest)
		return
	}

	longURLRaw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		http.Error(w, "can not read body", http.StatusBadRequest)
		return
	}
	longURL := string(longURLRaw)
	if err = api.ValidateURL(longURL); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	id, err := s.Service.Shorten(ctx, uid, longURL)
	var conflict entity.ErrConflict
	w.Header().Set("Content-Type", ContentTypeURIList)
	if err != nil {
		if errors.As(err, &conflict) {
			w.WriteHeader(http.StatusConflict)
		} else {
			http.Error(w, "oops!", http.StatusInternalServerError)
			log.Println("Shorten error", err)
			return
		}
	} else {
		w.WriteHeader(http.StatusCreated)
	}
	if _, err = io.Copy(w, strings.NewReader(s.URLPrefix+string(id))); err != nil {
		log.Println("error reading")
		return
	}
}

func (s *API) HandleGet(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := entity.ID(strings.TrimLeft(mux.Vars(r)["id"], "/"))
	gone, err := s.Service.IsGone(ctx, id)
	if err != nil {
		http.Error(w, "oops!", http.StatusInternalServerError)
		return
	}
	if gone {
		http.Error(w, "oops!", http.StatusGone)
		return
	}
	longURL, err := s.Service.Enlarge(ctx, id)
	var bad entity.BadRequest
	if errors.As(err, &bad) {
		http.Error(w, bad.Unwrap().Error(), http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "oops!", http.StatusInternalServerError)
		log.Println("Enlarge error", err)
		return
	}
	http.Redirect(w, r, longURL, http.StatusTemporaryRedirect)
}

func (s *API) HandleBatch(w http.ResponseWriter, _ *http.Request) {
	http.Error(w, "Not Implemented", http.StatusNotImplemented)
}

func (s *API) HandleDelete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, ok := ctx.Value(entity.UIDKey).(entity.UID)
	if !ok {
		log.Println("Unauthorized")
	}
	scanner := bufio.NewScanner(r.Body)
	var urls []entity.ID
	for scanner.Scan() {
		urls = append(urls, entity.ID(strings.TrimPrefix(scanner.Text(), s.URLPrefix)))
	}
	if scanner.Err() != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	s.Service.EraseTasks <- usecase.EraseTask{UID: uid, Urls: urls}
	w.WriteHeader(http.StatusAccepted)
}

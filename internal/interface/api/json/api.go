package jsonapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/nil-p0inter-dereference/url-shortener/internal/entity"
	"github.com/nil-p0inter-dereference/url-shortener/internal/interface/api"
	"github.com/nil-p0inter-dereference/url-shortener/internal/usecase"
)

const (
	ContentType     = "Content-Type"
	ContentTypeJSON = "application/json"
)

type API struct {
	URLPrefix string
	Service   *usecase.ShortenerService
}

type Req struct {
	URL string `json:"url"`
}

type Resp struct {
	Result string `json:"result"`
}

type BatchReq struct {
	CorrelationID string `json:"correlation_id"`
	OriginalURL   string `json:"original_url"`
}

type BatchResp struct {
	CorrelationID string `json:"correlation_id"`
	ShortURL      string `json:"short_url"`
}

type DelReq struct {
	Urls []string
}

func (j *API) HandlePost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, ok := ctx.Value(entity.UIDKey).(entity.UID)
	if !ok {
		log.Println("Unauthorized")
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		http.Error(w, "can not read body", http.StatusBadRequest)
		return
	}
	if r.Header.Get(ContentType) != ContentTypeJSON {
		http.Error(w, "not JSON", http.StatusBadRequest)
		return
	}
	var req Req
	err = json.Unmarshal(raw, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	longURL := req.URL
	if err := api.ValidateURL(longURL); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	id, err := j.Service.Shorten(ctx, uid, longURL)
	var conflict entity.ErrConflict
	resp := Resp{j.URLPrefix + string(id)}
	w.Header().Set(ContentType, ContentTypeJSON)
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
	raw, err = json.Marshal(&resp)
	if err != nil {
		http.Error(w, "oops!", http.StatusInternalServerError)
		log.Println("Shorten error", err)
		return
	}
	if _, err = io.Copy(w, bytes.NewReader(raw)); err != nil {
		log.Println(err)
		return
	}
}

func (j *API) HandleGet(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, ok := ctx.Value(entity.UIDKey).(entity.UID)
	if !ok {
		log.Println("Unauthorized")
	}
	urls, err := j.Service.GetHistory(ctx, uid)
	if err != nil {
		http.Error(w, "could not load URL history", http.StatusInternalServerError)
		log.Println("History error", err)
		return
	}
	for i := range urls {
		urls[i].ShortURL = entity.ID(j.URLPrefix + string(urls[i].ShortURL))
	}

	w.Header().Set(ContentType, ContentTypeJSON)
	raw, err := json.Marshal(&urls)
	if err != nil {
		http.Error(w, "could not encode URL history", http.StatusInternalServerError)
		log.Println("History error", err)
		return
	}
	if _, err = io.Copy(w, bytes.NewReader(raw)); err != nil {
		log.Println(err)
		return
	}
}

func (j *API) HandleBatch(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, ok := ctx.Value(entity.UIDKey).(entity.UID)
	if !ok {
		log.Println("Unauthorized")
	}
	if r.Header.Get(ContentType) != ContentTypeJSON {
		http.Error(w, "not JSON", http.StatusBadRequest)
		return
	}
	var requests []BatchReq
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(&requests); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var responses []BatchResp
	for _, req := range requests {
		if err := api.ValidateURL(req.OriginalURL); err != nil {
			http.Error(w, "invalid original_url in batch: "+err.Error(), http.StatusBadRequest)
			return
		}
		shortURL, err := j.Service.Shorten(ctx, uid, req.OriginalURL)
		if err != nil {
			log.Println("Batch shorten error", err)
			http.Error(w, "could not shorten URL", http.StatusInternalServerError)
			return
		}
		responses = append(responses, BatchResp{
			CorrelationID: req.CorrelationID,
			ShortURL:      j.URLPrefix + string(shortURL),
		})
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(responses)
}

func (j *API) HandleDelete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, ok := ctx.Value(entity.UIDKey).(entity.UID)
	if !ok {
		log.Println("Unauthorized")
	}
	if r.Header.Get(ContentType) != ContentTypeJSON {
		http.Error(w, "not JSON", http.StatusBadRequest)
		return
	}
	var urls []entity.ID
	if err := json.NewDecoder(r.Body).Decode(&urls); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	for i, url := range urls {
		urls[i] = entity.ID(strings.TrimPrefix(string(url), j.URLPrefix))
	}
	j.Service.EraseTasks <- usecase.EraseTask{UID: uid, Urls: urls}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
}

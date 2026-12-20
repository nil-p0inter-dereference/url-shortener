package router

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/nil-p0inter-dereference/url-shortener/internal/interface/api"
	"github.com/nil-p0inter-dereference/url-shortener/internal/interface/http/health"
	"github.com/nil-p0inter-dereference/url-shortener/internal/interface/http/middleware/auth"
	"github.com/nil-p0inter-dereference/url-shortener/internal/interface/http/middleware/compress"
)

const (
	JSONAPIPath = "/api/shorten"
	HistoryPath = "/api/user/urls"
	BatchPath   = "/api/shorten/batch"
)

func NewRouter(s, j api.API, healthHandler *health.Handler) *mux.Router {
	router := mux.NewRouter()
	router.Use(auth.Session)
	if healthHandler != nil {
		router.HandleFunc("/ping", healthHandler.PingHandler)
	}
	router.HandleFunc("/", compress.ConsiderGZIP(s.HandlePost)).Methods(http.MethodPost)
	router.HandleFunc("/{id}", compress.ConsiderGZIP(s.HandleGet)).Methods(http.MethodGet)
	router.HandleFunc(JSONAPIPath, compress.ConsiderGZIP(j.HandlePost)).Methods(http.MethodPost)
	router.HandleFunc(HistoryPath, compress.ConsiderGZIP(j.HandleGet)).Methods(http.MethodGet)
	router.HandleFunc(BatchPath, compress.ConsiderGZIP(j.HandleBatch)).Methods(http.MethodPost)
	router.HandleFunc(HistoryPath, compress.ConsiderGZIP(j.HandleDelete)).Methods(http.MethodDelete)
	return router
}

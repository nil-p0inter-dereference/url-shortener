package main

import (
	"log"
	"net/http"

	"github.com/nil-p0inter-dereference/url-shortener/config"
	"github.com/nil-p0inter-dereference/url-shortener/internal/adapter/macer/sha3"
	"github.com/nil-p0inter-dereference/url-shortener/internal/adapter/storage"
	"github.com/nil-p0inter-dereference/url-shortener/internal/adapter/storage/database"
	"github.com/nil-p0inter-dereference/url-shortener/internal/adapter/storage/file"
	"github.com/nil-p0inter-dereference/url-shortener/internal/adapter/storage/mem"
	"github.com/nil-p0inter-dereference/url-shortener/internal/infrastructure/postgres"
	jsonapi "github.com/nil-p0inter-dereference/url-shortener/internal/interface/api/json"
	simpleapi "github.com/nil-p0inter-dereference/url-shortener/internal/interface/api/simple"
	"github.com/nil-p0inter-dereference/url-shortener/internal/interface/http/health"
	"github.com/nil-p0inter-dereference/url-shortener/internal/interface/http/router"
	"github.com/nil-p0inter-dereference/url-shortener/internal/usecase"
)

func main() {
	cfg := *config.Load()
	var s storage.Storage
	var healthHandler *health.Handler
	switch {
	case cfg.DSN != "":
		db, err := postgres.New(cfg.DSN)
		if err != nil {
			log.Fatal(err)
		}
		healthHandler = health.NewHandler(db)
		s = database.New(sha3.New, db)
	case cfg.StoragePath != "":
		s = file.New(sha3.New, cfg.StoragePath)
	default:
		s = mem.New(sha3.New)
	}
	service := usecase.NewShortenerService(s)
	simpleAPI := &simpleapi.API{URLPrefix: cfg.URLPrefix, Service: service}
	jsonAPI := &jsonapi.API{URLPrefix: simpleAPI.URLPrefix, Service: simpleAPI.Service}
	r := router.NewRouter(simpleAPI, jsonAPI, healthHandler)
	log.Fatal(http.ListenAndServe(cfg.BindAddr, r))
}

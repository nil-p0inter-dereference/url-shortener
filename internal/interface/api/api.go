package api

import (
	"errors"
	"net/http"
	"net/url"
)

const (
	URLMaxLen = 1000
)

func ValidateURL(longURL string) error {
	if len(longURL) > URLMaxLen {
		return errors.New("too long")
	}
	_, err := url.ParseRequestURI(longURL)
	return err
}

type API interface {
	HandlePost(w http.ResponseWriter, r *http.Request)
	HandleGet(w http.ResponseWriter, r *http.Request)
	HandleBatch(w http.ResponseWriter, r *http.Request)
	HandleDelete(w http.ResponseWriter, r *http.Request)
}

package compress

import (
	"compress/gzip"
	"net/http"
)

const (
	AcceptEncoding  = "Accept-Encoding"
	ContentEncoding = "Content-Encoding"
	GZIP            = "gzip"
)

type GZIPedResponseWriter struct {
	w  http.ResponseWriter
	gz *gzip.Writer
}

func (w *GZIPedResponseWriter) Header() http.Header {
	return w.w.Header()
}

func (w *GZIPedResponseWriter) WriteHeader(statusCode int) {
	w.w.WriteHeader(statusCode)
}

func (w *GZIPedResponseWriter) Write(data []byte) (int, error) {
	return w.gz.Write(data)
}

func ConsiderGZIP(handlerFunc http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(ContentEncoding) == GZIP {
			gz, err := gzip.NewReader(r.Body)
			if err != nil {
				http.Error(w, "can not decompress body", http.StatusBadRequest)
				return
			}
			r.Body = gz
		}
		handlerFunc(w, r)
	}
}

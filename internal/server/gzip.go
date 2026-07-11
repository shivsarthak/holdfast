package server

import (
	"compress/gzip"
	"net/http"
	"strings"
)

// gzipJSON compresses application/json responses for clients that accept it.
// Listing JSON is highly repetitive — compression shrinks a full 500-file
// page from ~120 KB to a few KB, which is what keeps large-folder browsing
// fast on phones and slow links. Downloads, previews, and static assets keep
// their own content types and pass through untouched.
func gzipJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		writer := &gzipJSONWriter{ResponseWriter: w}
		defer writer.close()
		next.ServeHTTP(writer, r)
	})
}

// gzipJSONWriter defers the compress-or-not decision to the first write,
// when the handler has set its Content-Type.
type gzipJSONWriter struct {
	http.ResponseWriter
	gz      *gzip.Writer
	decided bool
}

func (w *gzipJSONWriter) decide() {
	if w.decided {
		return
	}
	w.decided = true
	contentType := w.Header().Get("Content-Type")
	if !strings.HasPrefix(contentType, "application/json") || w.Header().Get("Content-Encoding") != "" {
		return
	}
	w.Header().Set("Content-Encoding", "gzip")
	w.Header().Add("Vary", "Accept-Encoding")
	// The compressed length isn't knowable up front.
	w.Header().Del("Content-Length")
	w.gz = gzip.NewWriter(w.ResponseWriter)
}

func (w *gzipJSONWriter) WriteHeader(status int) {
	w.decide()
	w.ResponseWriter.WriteHeader(status)
}

func (w *gzipJSONWriter) Write(p []byte) (int, error) {
	w.decide()
	if w.gz != nil {
		return w.gz.Write(p)
	}
	return w.ResponseWriter.Write(p)
}

func (w *gzipJSONWriter) close() {
	if w.gz != nil {
		_ = w.gz.Close()
	}
}

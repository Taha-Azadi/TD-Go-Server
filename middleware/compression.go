package middleware

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"
)

type gzipResponseWriter struct {
	io.Writer
	http.ResponseWriter
	minSize     int
	wroteHeader bool
}

func (g *gzipResponseWriter) WriteHeader(code int) {
	if !g.wroteHeader {
		g.wroteHeader = true
		ct := g.ResponseWriter.Header().Get("Content-Type")
		if shouldCompress(ct) && g.minSize > 0 {
			g.ResponseWriter.Header().Set("Content-Encoding", "gzip")
			g.ResponseWriter.Header().Del("Content-Length")
		}
		g.ResponseWriter.WriteHeader(code)
	}
}

func (g *gzipResponseWriter) Write(b []byte) (int, error) {
	if !g.wroteHeader {
		g.WriteHeader(http.StatusOK)
	}
	return g.Writer.Write(b)
}

func Compression(level, minSize int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
				next.ServeHTTP(w, r)
				return
			}

			if w.Header().Get("Content-Encoding") != "" {
				next.ServeHTTP(w, r)
				return
			}

			var gz *gzip.Writer
			var err error

			switch {
			case level >= 1 && level <= 9:
				gz, err = gzip.NewWriterLevel(w, level)
			default:
				gz, err = gzip.NewWriterLevel(w, gzip.DefaultCompression)
			}

			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			defer gz.Close()

			wrapper := &gzipResponseWriter{
				Writer:         gz,
				ResponseWriter: w,
				minSize:        minSize,
			}

			next.ServeHTTP(wrapper, r)
		})
	}
}

func shouldCompress(contentType string) bool {
	compressible := []string{
		"text/",
		"application/json",
		"application/javascript",
		"application/xml",
		"application/rss",
		"application/atom",
	}
	for _, prefix := range compressible {
		if strings.HasPrefix(contentType, prefix) {
			return true
		}
	}
	return false
}
package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/google/uuid"
)

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(commons.HeaderRequestID)
		if id == "" {
			id = uuid.NewString()
		}
		w.Header().Set(commons.HeaderRequestID, id)
		next.ServeHTTP(w, r.WithContext(commons.WithRequestID(r.Context(), id)))
	})
}

func Logger(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(sw, r)
			log.Info(commons.LogEventRequest,
				commons.LogAttrMethod, r.Method,
				commons.LogAttrPath, r.URL.Path,
				commons.LogAttrStatus, sw.status,
				commons.LogAttrDurationMS, time.Since(start).Milliseconds(),
				commons.LogAttrRequestID, w.Header().Get(commons.HeaderRequestID),
			)
		})
	}
}

func CORS(allowedOrigin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(commons.HeaderAllowOrigin, allowedOrigin)
			w.Header().Set(commons.HeaderAllowHeaders, commons.CORSAllowHeadersValue)
			w.Header().Set(commons.HeaderAllowMethods, commons.CORSAllowMethodsValue)
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

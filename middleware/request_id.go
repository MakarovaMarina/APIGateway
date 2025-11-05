package middleware

import (
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		reqID := uuid.New().String()

		w.Header().Set("X-Request-ID", reqID)

		start := time.Now()
		ip := r.RemoteAddr

		log.Printf("[START] %s %s IP:%s RequestID:%s", r.Method, r.URL.Path, ip, reqID)

		next.ServeHTTP(w, r)

		duration := time.Since(start)
		log.Printf("[END] %s %s IP:%s RequestID:%s Duration:%s", r.Method, r.URL.Path, ip, reqID, duration)
	})
}

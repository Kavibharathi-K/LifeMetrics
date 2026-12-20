package logging

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"time"
)

func Configure() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds | log.LUTC)
	log.SetPrefix("lifemetrics ")
	log.Println("component=system event=configured")
}

func RequestMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = newRequestID()
		}
		w.Header().Set("X-Request-ID", requestID)

		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		started := time.Now()

		log.Printf(
			"component=http event=request_started request_id=%s method=%s path=%s remote=%s",
			requestID,
			r.Method,
			r.URL.Path,
			r.RemoteAddr,
		)

		next.ServeHTTP(recorder, r)

		log.Printf(
			"component=http event=request_completed request_id=%s method=%s path=%s status=%d duration_ms=%d",
			requestID,
			r.Method,
			r.URL.Path,
			recorder.status,
			time.Since(started).Milliseconds(),
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func newRequestID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return time.Now().UTC().Format("20060102T150405.000000000")
	}
	return hex.EncodeToString(bytes)
}

package httpapi

import (
    "net/http"
    "time"
    "log"
)

type statusWriter struct {
    http.ResponseWriter
    statusCode int
}

func (sw *statusWriter) WriteHeader(code int) {
    if sw.statusCode != 0 {
        return
    }

    sw.statusCode = code
    sw.ResponseWriter.WriteHeader(code)
}

func (sw *statusWriter) Write(b []byte) (int, error) {
    if sw.statusCode == 0 {
        sw.WriteHeader(http.StatusOK)
    }

    return sw.ResponseWriter.Write(b)
}

func LoggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

        start := time.Now()

        sw := &statusWriter{
            ResponseWriter: w,
        }

        next.ServeHTTP(sw, r)

        duration := time.Since(start)

        log.Printf(
            "method=%s path=%s status=%d duration=%s",
            r.Method,
            r.URL.Path,
            sw.statusCode,
            duration,
        )
    })
}
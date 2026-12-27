package httpapi

import "net/http"

func LoggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

        fmt.Println("Before handler")

        next.ServeHTTP(w, r)

        fmt.Println("After handler")

    })
}
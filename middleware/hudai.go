package middleware

import (
	"log"
	"net/http"
	"time"
)

// next middleware k jodi ami call na dei tahole shudu hudai middleware e print hobe.
func Hudai(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		log.Println("Ami Hudai middleware")

		next.ServeHTTP(w, r)

		log.Println(r.Method, r.URL.Path, time.Since(start))
	})

}

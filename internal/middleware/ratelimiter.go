package middleware

import (
	"fmt"
	"go-rate-limiter/internal/algorithms"
	"log"
	"net/http"
)

func RateLimiter(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr

		allowed := algorithms.AllowSlidingWindow(ip)
		fmt.Println(allowed)
		if !allowed {
			http.Error(w, "Too many requests", http.StatusTooManyRequests)
			return
		}
		log.Print("middleware strated")
		next.ServeHTTP(w, r)
		log.Print("middleware ended")

	})

}

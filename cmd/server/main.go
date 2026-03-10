package main

import (
	"fmt"
	"go-rate-limiter/internal/middleware"
	"go-rate-limiter/internal/storage"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {

	fmt.Fprintf(w, "Request successful")

}

func main() {
	storage.InitRedis()

	http.Handle("/api", middleware.RateLimiter(http.HandlerFunc(helloHandler)))
	http.ListenAndServe(":8080", nil)
}

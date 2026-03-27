package main

import (
	"fmt"
	"log"
	"net/http"

	"flourish-api/handlers"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/home", handlers.GetHome)
	mux.HandleFunc("GET /api/podcasts", handlers.GetPodcasts)

	handler := corsMiddleware(mux)

	fmt.Println("Flourish API running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

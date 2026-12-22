package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/snowsenpai/guild-server/internal/requests"
)

func main() {
	r := chi.NewRouter()

	r.Get("/requests", requests.ListRequests)

	http.ListenAndServe(":8080", r)
}

package main

import (
	"log"
	"net/http"

	"kit-fullstack/internal/handler"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/api/health", handler.Health)

	log.Println("API server listening on :8000")
	log.Fatal(http.ListenAndServe(":8000", r))
}

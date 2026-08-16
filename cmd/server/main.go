package main

import (
	"log"
	"net/http"

	"github.com/example/hydrological-sampling-bottle/internal/clock"
	"github.com/example/hydrological-sampling-bottle/internal/handler"
	"github.com/example/hydrological-sampling-bottle/internal/service"
	"github.com/example/hydrological-sampling-bottle/internal/store"
)

func main() {
	memStore := store.NewMemoryStore()
	realClock := clock.NewRealClock()
	svc := service.NewService(memStore, realClock)
	h := handler.NewHandler(svc)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

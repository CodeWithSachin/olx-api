package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/CodeWithSachin/olx-api/internal/config"
	"github.com/CodeWithSachin/olx-api/internal/db"
	"github.com/CodeWithSachin/olx-api/internal/handlers"
)

func main() {
	cfg := config.MustLoad()

	db, err := db.Connect(cfg.DATABASE_URL)
	if err != nil {
		log.Fatalf("main.db.connect: %v", err)
	}

	fmt.Println("Starting OLX API Server")

	lh := handlers.NewListingHandler(db)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handlers.Healthz)
	mux.HandleFunc("GET /listings", lh.List)
	mux.HandleFunc("DELETE /listings/{id}", lh.Delete)

	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}
	fmt.Println("OLX API Server Started at PORT %v", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server Failed: %v", err)
	}
}

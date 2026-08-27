package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/CodeWithSachin/olx-api/internal/config"
)

func main() {
	cfg := config.MustLoad()

	fmt.Println("Starting OLX API Server")

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		w.Write([]byte(`{"status":"OK"}`))
	})

	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}
	fmt.Printf("OLX API Server Started at PORT %v", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server Failed: %v", err)
	}
}

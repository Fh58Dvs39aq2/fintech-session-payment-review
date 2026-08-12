package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"example.com/fintech-session-gateway/fintech"
)

func main() {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		log.Fatal("INFRAI_API_KEY is required")
	}

	client := fintech.NewInfraiClient(key, &http.Client{Timeout: 10 * time.Second})
	service := fintech.NewService(client, time.Now)
	server := &http.Server{
		Addr:              ":8080",
		Handler:           fintech.NewHandler(service),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("fintech auth listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}

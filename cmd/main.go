package main

import (
	"log"
	"net/http"

	"github.com/example/app/internal/hello"
)

func main() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(hello.Message)); err != nil {
			log.Printf("write response: %v", err)
		}
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: handler,
	}

	log.Println("listening on :8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

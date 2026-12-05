package main

import (
	"log"
	"net/http"
	"os"

	"github.com/JoaoPaulo2205/trabalho-final-ed2/internal/ui"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := ui.NewMockServer()
	log.Printf("Servidor rodando em http://localhost:%s", port)
	if err := http.ListenAndServe(":"+port, srv.Handler()); err != nil {
		log.Fatal(err)
	}
}

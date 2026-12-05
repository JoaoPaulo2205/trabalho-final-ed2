package main

import (
	"log"
	"net/http"

	"github.com/JoaoPaulo2205/trabalho-final-ed2/internal/ui"
)

func main() {
	srv := ui.NewMockServer()
	log.Println("Servidor rodando em http://localhost:8080")
	if err := http.ListenAndServe(":8080", srv.Handler()); err != nil {
		log.Fatal(err)
	}
}

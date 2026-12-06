package main

import (
	"log"
	"net/http"
	"os"

	"github.com/JoaoPaulo2205/trabalho-final-ed2/internal/router"
	"github.com/JoaoPaulo2205/trabalho-final-ed2/internal/ui"
)

func main() {
	osmPath := os.Getenv("OSM_MAP_PATH")
	if osmPath == "" {
		osmPath = "data/mapa.osm"
	}

	svc := router.NewRouterService()
	if err := svc.LoadFromOSM(osmPath); err != nil {
		log.Fatal(err)
	}

	srv := ui.NewServer(svc, svc.Graph())
	log.Println("Servidor rodando em http://localhost:8080")
	if err := http.ListenAndServe(":8080", srv.Handler()); err != nil {
		log.Fatal(err)
	}
}

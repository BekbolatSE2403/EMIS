package main

import (
	"log"

	"github.com/BekbolatSE2403/EMIS/backend/internal/platform/httpserver"
)

func main() {
	server := httpserver.New("127.0.0.1:8080")

	log.Println("EMIS Backend started on port 8080")

	if err := server.Start(); err != nil {
		log.Fatal(err)
	}
}

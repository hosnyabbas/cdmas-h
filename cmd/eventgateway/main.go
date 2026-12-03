package main

import (
	"log"

	"github.com/hosnyabbas/cdmas-h/internal/gateway"
)

func main() {

	server := gateway.NewServer()

	log.Println("========================================")
	log.Println(" CDHMAS Event Gateway")
	log.Println("========================================")
	log.Println("WebSocket : ws://localhost:8080/events")
	log.Println("Publisher : POST http://localhost:8080/publish")
	log.Println("Listening on :8080")
	log.Println("========================================")

	err := server.Start(":8080")
	if err != nil {
		log.Fatal(err)
	}
}

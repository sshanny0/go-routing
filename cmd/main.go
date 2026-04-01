package main

import (
	"go-routing/cmd/api"
	"log"
)

func main() {
	server := api.NewAPIServer(":8000")
	if err := server.Run(); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

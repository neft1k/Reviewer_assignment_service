package main

import (
	"log"

	"Reviewer_assignment_service/internal/config"
	"Reviewer_assignment_service/internal/server"
)

func main() {
	port, err := config.GetPort()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	server.Start(port)
}

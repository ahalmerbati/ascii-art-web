package main

import (
	"ascii-art-web/back_end"
	"log"
)

func main() {
	err := back_end.StartServer()
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

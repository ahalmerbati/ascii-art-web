package main

import (
	"ascii-art-web/back_end"
	"log"
	"os"
)

func main() {
	args := os.Args[1:]

	if len(args) != 0 {
		log.Fatal("Command line arguments are not supported. Please run the program without any arguments.")
	}

	filesEdited := back_end.CheckBannersIntegrity()

	if filesEdited {
		log.Fatal("The files were edited")
	}
	
	err := back_end.StartServer()
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

package main

import (
	"ascii-art-web/back-end"
	"os"
)

func main() {
	args := os.Args[1:]

	functions.HandleArguments(args)
}

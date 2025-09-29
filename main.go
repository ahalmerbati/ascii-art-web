package main

import (
	"ascii-art-web/functions"
	"os"
)

func main() {
	args := os.Args[1:]

	functions.HandleArguments(args)
}

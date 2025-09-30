package main

import (
	"ascii-art-web/back_end"
	"os"
)

func main() {
	args := os.Args[1:]

	functions.HandleArguments(args)
}

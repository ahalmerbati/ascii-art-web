package main

import (
	"ascii-art-web/functions"
	"log"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]

	if len(args) > 2 || len(args) < 1 {
		log.Fatal("\n\nUsage: go run . [STRING] [BANNER]\n\nEX: go run . something standard")
	}

	fontType := ""

	if len(args) == 2 {
		fontType = strings.ToLower(args[1])
		if !(fontType == "standard" || fontType == "thinkertoy" || fontType == "shadow") {
			log.Fatal("\n\nUsage: go run . [STRING] [BANNER]\n\nEX: go run . something standard")
		}
	} else {
		fontType = "standard"
	}

	functions.ProcessAscii(args[0], fontType)
}

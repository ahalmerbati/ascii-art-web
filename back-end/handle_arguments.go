package functions

import (
	"log"
	"strings"
)

func HandleArguments(args []string) {
	if len(args) > 2 || len(args) < 1 {
		log.Fatal("\n\nUsage: go run . [STRING] [BANNER]\n\nEX: go run . something standard")
	}

	fontType := "standard"

	if len(args) == 2 {
		fontType = strings.ToLower(args[1])
		if !(fontType == "standard" || fontType == "thinkertoy" || fontType == "shadow") {
			log.Fatal("\n\nUsage: go run . [STRING] [BANNER]\n\nEX: go run . something standard")
		}
	}

	ProcessAscii(args[0], fontType)
}

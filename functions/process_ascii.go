package functions

import (
	"fmt"
	"log"
	"strings"
)

func ProcessAscii(content, fileType string) {
	content = strings.ReplaceAll(content, `\r`, "")
	content = strings.ReplaceAll(content, `\n`, "\n")
	content = strings.ReplaceAll(content, `\t`, "")

	if len(content) == 0 {
		return
	}

	onlyNewlines := true
	for _, r := range content {
		if r != '\n' {
			onlyNewlines = false
			break
		}
	}

	if onlyNewlines {
		newlineCount := strings.Count(content, "\n")
		for i := 0; i < newlineCount; i++ {
			fmt.Println()
		}
		return
	}

	splitInput := strings.Split(content, "\n")

	for _, line := range splitInput {
		arr := []rune(line)

		if len(arr) == 0 {
			fmt.Println()
			continue
		}

		posStart := make([]int, 0)
		posEnd := make([]int, 0)

		for i := 0; i < len(arr); i++ {
			if arr[i] < 32 || arr[i] > 126 {
				log.Fatal("Error: Invalid characters entered in the argument.")
			}
			posStart = append(posStart, ((int(arr[i])-32)*9)+1)
			posEnd = append(posEnd, posStart[i]+8)
		}

		allChars := make([][]string, len(arr))
		for i := 0; i < len(posStart); i++ {
			allChars[i] = FileOpener(fileType+".txt", posStart[i], posEnd[i])
		}

		for row := 0; row < 8; row++ {
			for _, charArt := range allChars {
				fmt.Print(charArt[row])
			}
			fmt.Println()
		}
	}
}

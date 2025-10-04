package functions

import (
	"fmt"
	"strings"
)

func ProcessAscii(content, fileType string) (string, error) {
	var result strings.Builder

	content = strings.ReplaceAll(content, `\r`, "")
	content = strings.ReplaceAll(content, `\t`, "")

	if len(content) == 0 {
		return "", nil
	}

	for _, r := range content {
		if r != '\n' && (r < 32 || r > 126) {
			return "", fmt.Errorf("error: invalid character '%v' entered in the argument", r)
		}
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
			result.WriteString("\n")
		}
		return result.String(), nil
	}

	splitInput := strings.Split(content, "\n")

	for _, line := range splitInput {
		arr := []rune(line)

		if len(arr) == 0 {
			result.WriteString("\n")
			continue
		}

		posStart := make([]int, 0)
		posEnd := make([]int, 0)

		for i := 0; i < len(arr); i++ {
			posStart = append(posStart, ((int(arr[i])-32)*9)+1)
			posEnd = append(posEnd, posStart[i]+8)
		}

		allChars := make([][]string, len(arr))
		for i := 0; i < len(posStart); i++ {
			allChars[i] = FileOpener(fileType+".txt", posStart[i], posEnd[i])
		}

		for row := 0; row < 8; row++ {
			for _, charArt := range allChars {
				result.WriteString(charArt[row])
			}
			result.WriteString("\n")
		}
	}
	return result.String(), nil
}

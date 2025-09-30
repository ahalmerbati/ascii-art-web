package functions

import (
	"bufio"
	"log"
	"os"
)

func FileOpener(fileType string, posStart, posEnd int) []string {
	file, err := os.Open("banners/" +fileType)
	if err != nil {
		log.Fatal("Error: Could not open the file")
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal("Error: There was a scanner error")
	}

	if len(lines) != 855 {
		log.Fatal("Error: The file has been edited. Restore it.")
	}

	return lines[posStart:posEnd]
}

package back_end 

import (
	"bufio"
	"fmt"
	"os"
)

func FileOpener(fileType string, posStart, posEnd int) []string {
	file, err := os.Open("banners/" + fileType)
	if err != nil {
		fmt.Printf("Error: Could not open the banner file '%s': %v\n", fileType, err)
		return nil
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error: Scanner error in file '%s': %v\n", fileType, err)
		return nil
	}

	if len(lines) != 855 {
		fmt.Printf("Error: The file '%s' has been edited. Restore it.\n", fileType)
		return nil
	}

	if posStart < 0 || posEnd > len(lines) || posStart >= posEnd {
		fmt.Printf("Error: Invalid position range for file '%s'.\n", fileType)
		return nil
	}

	return lines[posStart:posEnd]
}

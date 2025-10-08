package back_end 

import (
	"bufio"
	"fmt"
	"os"
)

func FileOpener(fileType string, posStart, posEnd int) ([]string, error) {
	file, err := os.Open("banners/" + fileType)
	if err != nil {
		return nil, fmt.Errorf("could not open the banner file '%s': %v\n", fileType, err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner error in file '%s': %v\n", fileType, err)
	}

	if len(lines) != 855 {
		return nil, fmt.Errorf("the file '%s' has been edited. Restore it.\n", fileType)
	}

	if posStart < 0 || posEnd > len(lines) || posStart >= posEnd {
		return nil, fmt.Errorf("invalid position range for file '%s'.\n", fileType)
	}

	return lines[posStart:posEnd], nil
}

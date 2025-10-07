package functions

import "os"

func fileWriter(FileType, c string) {
	f, _ := os.OpenFile(FileType, os.O_APPEND, 0644)
	defer f.Close()

	f.WriteString(c)
}

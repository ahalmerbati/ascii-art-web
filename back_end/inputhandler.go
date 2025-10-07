package functions

import "os"

func Inputhandler(content, fontType string) {

	file, err := os.Create("temp.txt")
	if err != nil {
		return
	}
	defer file.Close()

	content, err2 := ProcessAscii(content, fontType)

	if err2 != nil {
		return
	}
	_, err3 := file.WriteString(content)
	if err3 != nil {
		return
	}

	err4 := os.Remove("temp.txt")
	if err4 != nil {
		return
	}

}

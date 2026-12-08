package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	file, err := os.Open("messages.txt")
	check(err)
	defer file.Close()

	buf := make([]byte, 8)
	currentLine := ""
	for {
		data, err := file.Read(buf)
		if data > 0 {
			parts := strings.Split(string(buf[:data]), "\n")
			for i := 0; i < len(parts)-1; i++ {
				currentLine += parts[i]
				fmt.Printf("read: %s\n", currentLine)
				currentLine = ""
			}
			currentLine += parts[len(parts)-1]
		}
		if err == io.EOF {
			break
		}
		check(err)
	}
	if currentLine != "" {
		fmt.Printf("read: %s\n", currentLine)
	}
}

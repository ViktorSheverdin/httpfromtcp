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

func getLinesChannel(f io.ReadCloser) <-chan string {
	linesChannel := make(chan string)

	go func() {
		defer close(linesChannel)
		defer f.Close()

		currentLine := ""
		buf := make([]byte, 8)
		for {
			data, err := f.Read(buf)

			if data > 0 {
				parts := strings.Split(string(buf[:data]), "\n")
				for i := 0; i < len(parts)-1; i++ {
					currentLine += parts[i]
					linesChannel <- currentLine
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
			linesChannel <- currentLine
		}
	}()

	return linesChannel
}

func main() {
	file, err := os.Open("messages.txt")
	check(err)
	lines := getLinesChannel(file)
	for line := range lines {
		fmt.Printf("read: %s\n", line)
	}
}

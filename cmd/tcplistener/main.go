package main

import (
	"fmt"
	"io"
	"net"
	"strings"
)

func check(e error) error {
	if e != nil {
		return fmt.Errorf("error: %s", e)
	}
	return nil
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
	ln, err := net.Listen("tcp", ":42069")
	check(err)

	defer ln.Close()
	for {
		conn, err := ln.Accept()
		check(err)
		fmt.Println("Connection started")

		lines := getLinesChannel(conn)
		for line := range lines {
			fmt.Println(line)
		}
		fmt.Println("Connection closed")
	}
}

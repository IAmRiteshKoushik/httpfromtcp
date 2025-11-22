package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

const inputFilePath = "messages.txt"

func main() {
	f, err := os.Open(inputFilePath)
	if err != nil {
		log.Fatalf("could not open %s: %s\n", inputFilePath, err)
	}

	linesChan := getLinesChannel(f)
	for line := range linesChan {
		fmt.Println("read:", line)
	}
}

func getLinesChannel(f io.ReadCloser) <-chan string {
	lines := make(chan string)

	// This is an async function and the return happens before this function
	// is done processing all the text available in the text file. It keeps
	// processing and sending it back to the channel
	go func() {
		defer f.Close()
		defer close(lines)

		currentLinesContent := ""
		for {
			b := make([]byte, 8)
			n, err := f.Read(b)
			if err != nil {
				if currentLinesContent != "" {
					lines <- currentLinesContent
				}
				if errors.Is(err, io.EOF) {
					break
				}
				fmt.Printf("error: %s\n", err.Error())
				return
			}
			str := string(b[n:])
			parts := strings.Split(str, "\n")
			for i := range len(parts) - 1 {
				lines <- fmt.Sprintf("%s%s", currentLinesContent, parts[i])
				currentLinesContent = ""
			}
			currentLinesContent += parts[len(parts)-1]
		}
	}()

	return lines
}

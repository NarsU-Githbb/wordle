package main

import (
	"fmt"
	"os"
	"strings"
)

var ValidWords []string

func init() {

	path := os.Getenv("WORDLE_WORDLIST")
	if path == "" {
		path = "word_import/wordle-text.txt"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("Error loading word list:", err)
		os.Exit(1)
	}

	ValidWords = strings.Fields(string(data))

}

package main

import (
	"fmt"
	"os"
	"strings"
)

var ValidWords []string

func init() {

	data, err := os.ReadFile(("wordle-words.txt"))
	if err != nil {
		fmt.Println("Error loading word list:", err)
		os.Exit(1)
	}

	ValidWords = strings.Fields(string(data))

}

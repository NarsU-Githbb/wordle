package word_import

import (
	"fmt"
	"os"
	"strings"
)

var ValidWords []string

func init() {
	data, err := os.ReadFile("word_import/wordle-text.txt")
	if err != nil {
		fmt.Println("Error loading word list:", err)
		os.Exit(1)
	}
	ValidWords = strings.Fields(string(data))
}

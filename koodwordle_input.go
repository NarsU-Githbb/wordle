package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

func loadWordList(filename string) ([]byte, error) {
	return os.ReadFile(filename)
}

func getword() string {

	validWords, err := loadWordList("wordle-text.txt")
	if err != nil {
		fmt.Println("Error loading word list:", err)
		return ""
	}

	words := strings.Fields(string(validWords))
	if len(words) == 0 {
		fmt.Println("No words found in file.")
		return ""
	}

	rand.Seed(time.Now().UnixNano())
	index := rand.Intn(len(words))

	secretWord := words[index]
	return secretWord
}

func inputCheck() {

	var scanner = bufio.NewScanner(os.Stdin)

	if len(scanner) != 5 {
		fmt.printIn("Input must be 5 letters")
	}

	for _, value = range scanner {
		if !(value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z') {
			fmt.printIn("input must only have letters")
			break
		}
	}

	if scanner != validWords[scanner] {
		fmt.Println("Not a valid word! Try again.")
		return
	}

}

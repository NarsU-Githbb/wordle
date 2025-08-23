package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"time"
)

func getword(validWords []string) string {

	if len(validWords) == 0 {
		fmt.Println("No words found in file.")
		return ""
	}

	rand.Seed(time.Now().UnixNano())
	index := rand.Intn(len(validWords))

	return validWords[index]
}

func inputCheck(validWords []string) string {

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Enter your guess: ")
	scanner.Scan()
	userInput := scanner.Text()

	if len(userInput) != 5 {
		fmt.Println("Input must be 5 letters")
		return ""
	}

	for _, value := range userInput {
		if !(value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z') {
			fmt.Println("input must only have letters")
			return ""
		}
	}

	for _, word := range validWords {
		if userInput == word {
			return userInput
		}

	}
	fmt.Println("Not a valid word! Try again.")
	return ""

}

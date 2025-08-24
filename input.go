package main

import (
	"bufio"
	"fmt"
	"os"
)

func getword(validWords []string, index int, scanner *bufio.Scanner) string {

	if len(validWords) == 0 {
		fmt.Println("No words found in file.")
		fmt.Print("Press Enter to exit...")
		if !scanner.Scan() {
			os.Exit(0)
		}
		return ""
	}

	if index < 0 || index >= len(validWords) {
		fmt.Printf("Invalid word number.")
		fmt.Print("Press Enter to exit...")
		if !scanner.Scan() {
			os.Exit(0)
		}
		return ""
	}

	//rand.Seed(time.Now().UnixNano())
	//index := rand.Intn(len(validWords)) <-- there was a secret word randomizer here it's gone now

	return validWords[index]
}

func inputCheck(validWords []string, scanner *bufio.Scanner) string {
	isLowercase := true
	for {
		fmt.Print("Enter your guess: ")
		fmt.Print("\n")
		if !scanner.Scan() {
			os.Exit(0)
		}
		userInput := scanner.Text()

		if len(userInput) != 5 {
			fmt.Println("Your guess must be exactly 5 letters long.")
			continue
		}

		for _, value := range userInput {
			if value < 'a' || value > 'z' {
				isLowercase = false
				break

			}
			if !isLowercase {
				fmt.Println(" Your guess must only contain lowercase letters.")
				continue
			}
		}
		for _, word := range validWords {
			if userInput == word {
				return userInput
			}

		}
		fmt.Println("Word not in list. Please enter a valid word.")

	}
}

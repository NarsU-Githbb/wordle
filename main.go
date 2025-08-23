package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"wordle/word_import"
)

var validWords []string = word_import.ValidWords

func main() {
	fmt.Println("Enter username:")
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Enter your guess: ")
	scanner.Scan()
	username := scanner.Text()

	fmt.Println("Welcome to Wordle! Guess the 5-letter word.")
	secret := getword(validWords)
	attempt := 6
	didWin := false
	for {
		action := inputCheck(validWords)
		feedback, remaining := guessValidation(action, secret)

		if action == secret {
			fmt.Println("Feedback:", feedback)
			fmt.Println("Congratulations! You guessed the word correctly!")
			fmt.Println("Would you want to see your stats? yes or no")
			scanner.Scan()
			answer := scanner.Text()
			if answer == "yes" {
				err := saveGameResult(username, secret, attempt, didWin)
				if err != nil {
					panic(err)
				}
				return

			}
			fmt.Println("Feedback:", feedback)
			fmt.Println("Remaining letters:", remaining)
			fmt.Println("Attempts remaining:", attempt-1)

			if attempt == 0 {
				fmt.Println("Feedback:", feedback)
				fmt.Println("No more attempts left. You lost!")
				fmt.Println("Secret word was:", secret)
				fmt.Println("Would you want to see your stats? yes or no")

				scanner.Scan()
				answer := scanner.Text()
				if answer == "yes" {
					err := saveGameResult(username, secret, attempt, didWin)
					if err != nil {
						panic(err)
					}
					return
				}

			}
		}
	}
}

func saveGameResult(username string, secret string, attempt int, didWin bool) error {
	result := "loss"
	if didWin {
		result = "win"
	}

	file, err := os.OpenFile("stats.csv", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	record := []string{username, secret, strconv.Itoa(attempt), result}
	return writer.Write(record)
}

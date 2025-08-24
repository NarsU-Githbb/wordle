package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	if len(os.Args) < 2 {
		fmt.Println("Please provide a number as command line argument")
		os.Exit(0)
	}

	index, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println("Invalid command-line argument. Please launch with a valid number.")
		os.Exit(0)
	}

	var validWords []string = ValidWords
	fmt.Print("Enter your username: ")
	secret := getword(validWords, index, scanner)
	if !scanner.Scan() {

		return
	}
	username := scanner.Text()

	fmt.Print("Welcome to Wordle! Guess the 5-letter word.\n")
	attempt := 6
	didWin := false
	alphabet := make(map[rune]bool)
	for {
		action := inputCheck(validWords, scanner)
		feedback, remaining := guessValidation(action, secret, alphabet)
		fmt.Println("Feedback:", feedback)
		fmt.Println("Remaining letters:", remaining)
		fmt.Println("Attempts remaining: ", attempt-1)
		attempt--

		if action == secret {
			didWin = true
			fmt.Println("Feedback:", feedback)
			fmt.Println("Congratulations! You've guessed the word correctly!")
			attemptsUsed := 6 - attempt
			saveGameResult(scanner, username, secret, attemptsUsed, didWin)
			return
		}

		if attempt == 0 {
			fmt.Println("Feedback:", feedback)
			fmt.Println("No more attempts left. You lost!")
			fmt.Println("Secret word was:", secret)
			attemptsUsed := 6
			saveGameResult(scanner, username, secret, attemptsUsed, didWin)
			return
		}
	}

}

func saveGameResult(scanner *bufio.Scanner, username string, secret string, attemptsUsed int, didWin bool) error {
	fmt.Print("Do you want to see your stats? (yes/no)")
	if !scanner.Scan() {
		return nil
	}
	answer := strings.ToLower(scanner.Text())

	if answer == "yes" {
		result := "loss"
		if didWin {
			result = "win"
		}

		err := storeStats(username, secret, attemptsUsed, result)
		if err != nil {
			return err
		}
		err = printStats(username, scanner)
		if err != nil {
			fmt.Println("Error printing stats:", err)
		}
	}
	return nil
}

func storeStats(username string, secret string, attemptsUsed int, result string) error {
	file, err := os.OpenFile("stats.csv", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	record := []string{username, secret, strconv.Itoa(attemptsUsed), result}
	return writer.Write(record)
}

func printStats(username string, scanner *bufio.Scanner) error {
	file, err := os.Open("stats.csv")
	if err != nil {
		return err
	}
	defer file.Close()
	reader := csv.NewReader(file)
	var gamesPlayed int
	var winCount int
	var totalAttempts int
	var rows []string

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		if record[0] == username {
			attemptsUsed, err := strconv.Atoi(record[2])
			if err != nil {
				return err
			}

			result := record[3]
			gamesPlayed++
			totalAttempts += attemptsUsed
			if result == "win" {
				winCount++
			}

			rows = append(rows, fmt.Sprintf("   %d     |  %s\n", attemptsUsed, result))
		}
	}
	if gamesPlayed == 0 {
		fmt.Printf("\nNo stats found for user '%s'.\n", username)
		return nil
	}

	fmt.Printf("\nStats for '%s':\n", username)
	fmt.Println("Attempts | Result")
	for _, row := range rows {
		fmt.Println(row)
	}

	averageAttempts := float64(totalAttempts) / float64(gamesPlayed)

	fmt.Println("\nSummary:")
	fmt.Printf("Games played: %d\n", gamesPlayed)
	fmt.Printf("Games won: %d\n", winCount)
	fmt.Printf("Average attempts per game: %.2f\n", averageAttempts)
	fmt.Print("Press Enter to exit...")
	if !scanner.Scan() {
		os.Exit(0)
	}

	return nil
}

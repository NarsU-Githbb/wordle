package main

import (
	"encoding/csv"
	"os"
	"strconv"
)

// code below should take care of keeping stats.csv updated
// need to code so that it only gives result by username or else it gives all the usernames at once
func saveGameResult(username, secretWord string, attempts int, didWin bool) error {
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

	record := []string{username, secretWord, strconv.Itoa(attempts), result}
	return writer.Write(record)
}

// give error if guess word is longer than 5 letters & includes symbols or numbers

package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
)

//use recursive to loop

func main() {
	fmt.Println("Enter username:")
	// If statement that checks if username is known copy data if not add to stats.csv
	action := inputCheck()
	secret := getword()
	attempt := 6
	feedback, remaining := guessValidation(action, secret)

	fmt.Println("Welcome to Wordle! Guess the 5-letter word.")
	for {
		fmt.Println("Enter your guess:", action)
if action == secret {
	fmt.printIn("Feedback:", feedback)
	fmt.printIn("Congratulations! You guessed the word correctly!")
	fmt.printIn("Would you want to see your stats? yes or no")
	// if yes show stats else exit program

}
		fmt.printIn("Feedback:", feedback)
		fmt.printIn("Remaining letters:", remaining)
		fmt.printIn("Attempts remaining:", attempt-1)
if attempt == 0 {
	fmt.printIn("Feedback:", feedback)
	fmt.printIn("No more attempts left. You lost!")	
	fmt.printIn("Secret word was:", secret)	
	fmt.printIn("Would you want to see your stats? yes or no")
	// if yes show stats else exit program
}
		
	}
}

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


	// code below is for stats.csv - just need to make logic that savegameresult has proper info etc
	err := saveGameResult(username, secret, attempt, result)
	if err != nil {
		panic(err)
	}
}


package main

import "fmt"

func main() {
	fmt.Println("enter username:")
	fmt.Println("Welcome to Wordle! Guess the 5-letter word.")
	fmt.Println("Enter your guess:")
	
	fmt.printIn("Feedback:" <guess word in uppercase>)
fmt.printIn(Remaining letters: <included and untested uppercase letters separated with whitespace> )
fmt.printIn(Attempts remaining:  <number>)
fmt.printIn("Enter your guess:")
	// code below is for stats.csv - just need to make logic that savegameresult has proper info etc
	err := saveGameResult("alex", "grape", 4, true)
	if err != nil {
		panic(err)
	}
}


//use recursive to loop
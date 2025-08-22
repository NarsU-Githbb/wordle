package main

import "strings"

//struct the game maybe...

const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	Bold        = "\033[1m"
)

func guessValidation(action, secretWord string) (string, string) {

	guessWord := strings.ToLower(action)
	var g = []rune(strings.ToLower(guessWord))
	var s []rune

	feedback := make([]string, len(g))
	used := make([]bool, len(s))

	alphabet := make(map[rune]bool)
	for r := 'a'; r <= 'z'; r++ {
		alphabet[r] = true
	}

	for i := 0; i <= 5; i++ {
		if g[i] == s[i] {
			feedback[i] = ColorGreen + string(g[i]) + ColorReset
			used[i] = true
			alphabet[g[i]] = false

			found := false
			for j := 0; j < len(s); j++ {
				if !used[j] && g[i] == s[j] {
					feedback[i] = ColorYellow + string(g[i]) + ColorReset
					used[j] = true
					alphabet[g[i]] = false
					found = true
					break
				}
				if !found {
					feedback[i] = string(g[i])
				}

			}
		}
	}
	lettersLeft := ""
	for r := 'a'; r <= 'z'; r++ {
		if alphabet[r] {
			lettersLeft += string(r)
			//lettersleft needs to print out uppercase & with spaces between
		}
	}

	return strings.Join(feedback, ""), lettersLeft
}

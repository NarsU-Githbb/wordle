package main

import "strings"

const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	gray        = "\033[37m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	Bold        = "\033[1m"
)

func guessValidation(action string, secret string, alphabet map[rune]bool) (string, string) {

	var try = []rune(strings.ToLower(action))
	var solution = []rune(strings.ToLower(secret))

	feedback := make([]string, len(try))
	used := make([]bool, len(solution))
	grayLetters := make(map[rune]bool)

	for _, r := range try {
		alphabet[r] = true
	}

	for i := 0; i < len(try); i++ {
		if try[i] == solution[i] {
			feedback[i] = ColorGreen + strings.ToUpper(string(try[i])) + ColorReset
			used[i] = true

		}
	}

	for i := 0; i < len(try); i++ {
		if feedback[i] != "" {
			continue
		}
		found := false
		for j := 0; j < len(solution); j++ {
			if !used[j] && try[i] == solution[j] {
				feedback[i] = ColorYellow + strings.ToUpper(string(try[i])) + ColorReset
				used[j] = true
				found = true
				break
			}
		}
		if !found {
			feedback[i] = gray + strings.ToUpper(string(try[i])) + ColorReset
			grayLetters[try[i]] = true
		}

	}

	lettersLeft := ""
	for r := 'a'; r <= 'z'; r++ {
		if grayLetters[r] {
			continue
		}

		lettersLeft += strings.ToUpper(string(r)) + " "

	}
	lettersLeft = strings.TrimSpace(lettersLeft)

	return strings.Join(feedback, ""), lettersLeft
}

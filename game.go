package main

import "strings"

const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	Bold        = "\033[1m"
)

func guessValidation(action, secret string) (string, string) {

	guessWord := strings.ToLower(action)
	var try = []rune(strings.ToLower(guessWord))
	var solution = []rune(strings.ToLower(secret))

	feedback := make([]string, len(try))
	used := make([]bool, len(solution))

	alphabet := make(map[rune]bool)
	for r := 'a'; r <= 'z'; r++ {
		alphabet[r] = true
	}

	for i := 0; i <= 4; i++ {
		if try[i] == solution[i] {
			feedback[i] = ColorGreen + string(try[i]) + ColorReset
			used[i] = true
			alphabet[try[i]] = false
		}
		found := false
		for j := 0; j < len(solution); j++ {
			if !used[j] && try[i] == solution[j] {
				feedback[i] = ColorYellow + string(try[i]) + ColorReset
				used[j] = true
				alphabet[try[i]] = false
				found = true
				break
			}
			if !found {
				feedback[i] = string(try[i])
			}

		}
	}

	lettersLeft := ""
	for r := 'a'; r <= 'z'; r++ {
		if alphabet[r] {
			lettersLeft += strings.ToUpper(string(r)) + " "

		}

	}
	lettersLeft = strings.TrimSpace(lettersLeft)

	return strings.Join(feedback, ""), lettersLeft
}

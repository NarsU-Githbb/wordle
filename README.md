# koodWordle

Wordle game that you can play in your terminal.

How does it work:

1. Clone the depository writing "git clone https://gitea.kood.tech/anssipeltoniemi/koodWordle.git" into your terminal.
2. Go to the depository directory called koodWordle & write "go run . [word corresponding number between 0-14854]" to play.
3. Give your username & press enter (this username will track your stats over multiple sessions).
4. Write 5-letter word & press enter (make sure your word is in lowercase & doesn't have numbers, symbols or any spaces).
5. The game will give feedback & then you may guess again until your guess is correct or not (you have 6 attempts to try & guess the correct word).
6. After your session is over, the game will ask if you want to see your stats. Write 'yes' (in lowercase) if you do. Otherwise write 'no' & the game will automatically exit.
7. Read the rules down below! It will tell you how to play Wordle & how the feedback system works.


## 📖 Wordle Game Rules

**Wordle** is a word-guessing game where the player has 6 attempts to guess a secret 5-letter word. After each guess, the game provides feedback to help guide the player toward the correct word.

### 🟩🟨⬜ Feedback System

After each guess, the game shows feedback using colored letters as a hint:

- 🟩 **Green**: The letter is in the correct position.
- 🟨 **Yellow**: The letter is in the word but in the wrong position.
- ⬜ **Gray**: The letter is not in the word at all.

### 🎯 Game Objective

Guess the secret 5-letter word in **6 tries or fewer** using the feedback from each guess to improve your next one.

### 🧠 Example

Secret Word: `crane`  
Player Guess: `reach`

Feedback:

- `r` = 🟨 (in the word, wrong position)  
- `e` = 🟨  
- `a` = 🟩 (correct position)  
- `c` = 🟨  
- `h` = ⬜ (not in the word, will be deleted from remaining letters)

### 🅰️ Remaining Letters

With each round, the game shows you which **letters are still unused**, helping you avoid repeating guesses.

Example:  

Remaining letters: a b c d e f g i j k l m n o p q r s t u v w x y z

Used incorrect letters will be hidden as you go.

### 🔁 Attempts Left

After every guess, the game shows how many **attempts** you have remaining. You get **6 total attempts** to guess the word correctly.

Use the feedback to make better guesses until you either guess the word or run out of attempts.

Good luck and have fun!
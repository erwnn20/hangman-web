package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type Hangman struct {
	MaxAttempts    int
	Attempts       int
	WordToFind     string
	CorrectLetters []bool
	Checked        []string
	message        string
	status         int
	save           Save
}

var filePath, _ = filepath.Abs("")

func Play() {
	var game Hangman
	game.newGame(&game)
	fmt.Print("\n")

	for game.status == 0 {
		game.printHangman()
		game.printWord()
		fmt.Print("\n")
		fmt.Println(game.Attempts, " remaining attempts")
		game.printChecked()
		game.makeChoice(&game)

		fmt.Print("\n\n", strings.Repeat("-", 50), "\n\n")
		game.printMessage(&game)

		game.checkStatus(&game)
	}

	game.EndGame()

}

func (Hangman) initGame(game *Hangman, wordsFile string, lives int) {
	game.MaxAttempts = lives
	game.Attempts = game.MaxAttempts
	game.WordToFind = game.initWord(wordsFile)
	if game.WordToFind != "" {
		game.CorrectLetters = game.initCorrectLetters(game.WordToFind)
		game.Checked = game.initChecked(game.WordToFind, game.CorrectLetters)

	} else {
		game.CorrectLetters = []bool{}
		game.Checked = []string{}
		game.status = -3
	}
	game.save.initSave(&game.save)
}

func (game Hangman) initWord(file string) string {
	println("dict : ", file, " ...initWord")
	if file == "" {
		return ""
	}
	data, err := os.ReadFile(filePath + "/util/dictionaries/" + file)
	if err != nil {
		fmt.Println("File error : ", err)
		return ""
	}
	if len(data) == 0 {
		fmt.Println("Empty file, please change file")
		return ""
	}
	var nbrWords = 1
	for _, i := range data {
		if i == 10 {
			nbrWords++
		}
	}
	var wordRank = rand.Intn(nbrWords)
	var rank int
	for _, i := range data {
		if wordRank <= 0 {
			break
		}
		rank++
		if i == 10 {
			wordRank--
		}
	}
	var wordFind []byte
	for _, i := range data[rank:] {
		if i != 13 {
			wordFind = append(wordFind, i)
		} else {
			break
		}
	}
	if len(wordFind) == 0 {
		return game.initWord(file)
	}
	return strings.ToLower(string(wordFind))
}

func (game Hangman) initCorrectLetters(word string) []bool {
	var correctLetters = make([]bool, len(word))
	var nbrLettersRevealed = len(word)/2 - 1
	var loop = 5
	for nbrLettersRevealed > 0 && loop > 0 {
		j := rand.Intn(len(word))
		char := string(word[j])
		if strings.Count(word, char) <= nbrLettersRevealed {
			for i, letter := range word {
				if string(letter) == char {
					correctLetters[i] = true
					nbrLettersRevealed--
				}
			}
		}
		loop--
	}
	return correctLetters
}

func (game Hangman) initChecked(word string, correct []bool) []string {
	var letters []string
	for i, letter := range word {
		if correct[i] {
			listAddS(&letters, strings.ToLower(string(letter)))
		}
	}
	return letters
}

func (game Hangman) initDiff() string {
	files, errFiles := os.ReadDir(filePath + "/util/dictionaries/")
	if errFiles != nil {
		fmt.Println(errFiles)
	}
	if len(files) == 0 {
		fmt.Println("No dictionary file")
		return ""
	}
	if len(files) == 1 {
		return files[0].Name()
	}
	var dictionary string
	var indexFile []string
	var input int
	var err error
	for {
		indexFile = game.printDictionaries()
		fmt.Print("Select a text file : ")
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			input, err = strconv.Atoi(scanner.Text())
		}
		if err != nil || !(1 <= input && input <= len(indexFile)) {
			fmt.Println("Incorrect input, please enter a number between 1-", len(indexFile))
		} else {
			dictionary = indexFile[input-1]
			break
		}
	}
	return dictionary
}

func (Hangman) newGame(game *Hangman) {
	game.save.initSave(&game.save)
	var input string
	for {
		if len(game.save.saveFiles) > 0 {
			fmt.Print("1 : Manage saves\n2 : Start a new game\nWhat do you want to do ? ")
			scanner := bufio.NewScanner(os.Stdin)
			if scanner.Scan() {
				input = scanner.Text()
			}
			choice, err := strconv.Atoi(input)
			if err != nil || !(1 <= choice && choice <= 3) {
				fmt.Println("Please enter a number between 1-2")
			} else {
				switch choice {
				case 1:
					fmt.Print("\n")
					if game.save.manage(game) {
						return
					}
					break
				case 2:
					fmt.Print("\n")
					game.initGame(game, game.initDiff(), 10)
					return

				default:
					fmt.Println("Please enter a number between 1-2")
				}
			}
			fmt.Print("\n")
		} else {
			game.initGame(game, game.initDiff(), 10)
			return
		}

	}
}

func (game Hangman) printWord() {
	for i, letter := range game.WordToFind {
		if game.CorrectLetters[i] == true {
			fmt.Print(strings.ToUpper(string(letter)))
		} else {
			fmt.Print("_")
		}
		if i != len(game.WordToFind)-1 {
			fmt.Print(" ")
		}
	}
	fmt.Print("\n")
}

func (game Hangman) printHangman() {
	var hangStatus = game.MaxAttempts - game.Attempts
	fmt.Println("Hangman status : ", hangStatus)
	fmt.Print("\n")
}

func (game Hangman) printChecked() {
	var letterTried []string
	var wordTried []string

	var alphabet = "abcdefghijklmnopqrstuvwxyz"
	for _, letter := range alphabet {
		if slices.Contains(game.Checked, string(letter)) && !strings.Contains(game.WordToFind, string(letter)) {
			listAddS(&letterTried, strings.ToUpper(string(letter)))
		}
	}
	for _, word := range game.Checked {
		if len(word) > 1 {
			listAddS(&wordTried, strings.ToUpper(word))
		}
	}

	if len(letterTried) > 0 {
		fmt.Print("Letter tried : ")
		for i, l := range letterTried {
			fmt.Print(l)
			if i != len(letterTried) {
				fmt.Print(" ")
			}
		}
	}
	if len(wordTried) > 0 {
		fmt.Print("\nWords tried : ")
		for i, l := range wordTried {
			fmt.Print(l)
			if i != len(wordTried) {
				fmt.Print(" ")
			}
		}
	}
	fmt.Print("\n")
}

func (Hangman) printDictionaries() []string {
	files, errFiles := os.ReadDir(filePath + "/util/dictionaries/")
	if errFiles != nil {
		fmt.Println(errFiles)
	}
	var indexFile []string
	for _, file := range files {
		listAddS(&indexFile, file.Name())
	}
	fmt.Println("Dictionaries :")
	for i, file := range indexFile {
		fmt.Printf("%d. %s\n", i+1, file)
	}
	fmt.Print("\n")
	return indexFile
}

func (Hangman) printMessage(game *Hangman) {
	fmt.Println(game.message)
	game.message = ""
}

func (Hangman) makeChoice(game *Hangman) {
	var input string
	for {
		fmt.Print("Make choose : ")
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			input = checkInput(strings.ToLower(scanner.Text()))
		}
		if len(input) == 0 {
			fmt.Print("Incorrect input\n\n")
		} else {
			break
		}
	}

	if slices.Contains(game.Checked, input) {
		if strings.Contains(game.WordToFind, input) {
			game.message += fmt.Sprintf("\"%s\" has already been revealed\n", strings.ToUpper(input))
		} else {
			game.message += fmt.Sprintf("\"%s\" has already been tried\n", strings.ToUpper(input))
		}
	} else if input[0] == '-' {
		game.status = game.Command(game, input) // en teste
	} else if len(input) == 1 {
		if strings.Contains(game.WordToFind, input) {
			var time = 0
			for i, letter := range game.WordToFind {
				if string(letter) == input {
					game.CorrectLetters[i] = true
					time++
				}
			}
			game.message += fmt.Sprintf("\"%s\" is present %d times in the word\n", strings.ToUpper(input), time)
		} else {
			game.message += fmt.Sprintf("\"%s\" is not present in the word\n", strings.ToUpper(input))
			game.Attempts--
		}
		listAddS(&game.Checked, input)
	} else {
		if game.WordToFind == input {
			game.reveal()
		} else {
			game.message += fmt.Sprintf("\"%s\" is not the word\n", strings.ToUpper(input))
			game.Attempts -= 2
			listAddS(&game.Checked, input)
		}
	}
}

func (Hangman) checkStatus(game *Hangman) {
	if game.Attempts <= 0 {
		game.Attempts = 0
		game.status = -1
		return
	}

	var correctLetters = 0
	for _, i := range game.CorrectLetters {
		if i == true {
			correctLetters++
		}
	}
	if correctLetters == len(game.WordToFind) {
		game.status = 1
		return
	}

	if game.status != 0 {
		return
	}
	game.status = 0
}

func (game Hangman) reveal() {
	for i := range game.CorrectLetters {
		game.CorrectLetters[i] = true
	}
}

func (Hangman) Command(game *Hangman, input string) int {
	if input == "-test" {
		game.message += fmt.Sprintln("Test command")
		return -2
	}

	if len(input) >= 5 && (input == "-save" || input[:6] == "-save ") {
		var saveName string
		if len(input) > 6 {
			saveName = input[6:]
		}
		game.Save(game, saveName)
		return 2
	}

	game.message += fmt.Sprintln("Unknown command")
	return 0
}

func (Hangman) Save(game *Hangman, saveName string) {
	game.save.fileName = game.save.saveFileName(saveName)
	game.save.initSave(&game.save)
	game.save.Save(game)
}

func (game Hangman) EndGame() {
	game.printHangman()
	game.printWord()
	fmt.Print("\n")

	switch game.status {
	case 1:
		fmt.Println("Game won")
		break

	case -1:
		fmt.Println("Game Over")
		game.reveal()
		fmt.Print("The word was : ")
		game.printWord()
		break

	case -2:
		println("command")
		game.reveal()
		fmt.Print("The word was : ")
		game.printWord()
		break

	case 2:
		fmt.Println("Game saved")
		break

	case -3:
		fmt.Println("Error directory file")
		break

	default:
		fmt.Println("Game status error (", game.status, ")")
		break
	}
}

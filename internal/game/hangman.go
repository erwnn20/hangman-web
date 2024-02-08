package game

import (
	"bufio"
	"fmt"
	"hangman-web/pkg/utils"
	webUser "hangman-web/web/users"
	"math/rand"
	"os"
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
	Message        string
	Status         int
	Save           *Save
}

var filepath, _ = os.Getwd()

func Play() {
	var game Hangman
	game.NewGame(&game)
	fmt.Print("\n")

	for game.Status == 0 {
		game.printHangman()
		game.printWord()
		fmt.Print("\n")
		fmt.Println(game.Attempts, " remaining attempts")
		game.printChecked()
		game.makeChoice(&game)

		fmt.Print("\n\n", strings.Repeat("-", 50), "\n\n")
		game.printMessage(&game)

		game.CheckStatus(&game)
	}

	game.endGame()

}

func (Hangman) InitGame(game *Hangman, wordsFile string, lives int) {
	game.MaxAttempts = lives
	game.Attempts = game.MaxAttempts
	game.WordToFind = game.initWord(wordsFile)
	game.Message = ""
	game.Status = 0
	if game.WordToFind != "" {
		game.CorrectLetters = game.initCorrectLetters(game.WordToFind)
		game.Checked = game.initChecked(game.WordToFind, game.CorrectLetters)
	} else {
		game.CorrectLetters = []bool{}
		game.Checked = []string{}
		game.Status = -3
	}
	game.Save.InitSave(game.Save)
}

func (game Hangman) initWord(file string) string {
	if file == "" {
		return ""
	}
	data, errReadFile := os.ReadFile(filepath + "/internal/game/dictionaries/" + file)
	if errReadFile != nil {
		fmt.Printf("%s - errReadFile : %s\n", "initWord", errReadFile)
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

	//reveal not letter char
	for i, letter := range word {
		if !('a' <= letter && letter <= 'z') {
			correctLetters[i] = true
		}
	}

	var nbrLettersRevealed = (len(word)-utils.SliceBoolCount(correctLetters, true))/2 - 1
	var loop = 50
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
			utils.ListAddS(&letters, strings.ToLower(string(letter)))
		}
	}
	return letters
}

func (game Hangman) InitDiff() string {
	files, errReadDir := os.ReadDir(filepath + "/internal/game/dictionaries/")
	if errReadDir != nil {
		fmt.Printf("%s - errReadFile : %s\n", "InitDiff", errReadDir)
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

func (Hangman) NewGame(game *Hangman) {
	game.Save = new(Save)
	game.Save.InitSave(game.Save)
	var input string
	for {
		if len(game.Save.SaveFiles) > 0 {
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
					if game.Save.manage(game) {
						return
					}
					break
				case 2:
					fmt.Print("\n")
					game.InitGame(game, game.InitDiff(), 10)
					return

				default:
					fmt.Println("Please enter a number between 1-2")
				}
			}
			fmt.Print("\n")
		} else {
			game.InitGame(game, game.InitDiff(), 10)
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
			utils.ListAddS(&letterTried, strings.ToUpper(string(letter)))
		}
	}
	for _, word := range game.Checked {
		if len(word) > 1 {
			utils.ListAddS(&wordTried, strings.ToUpper(word))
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
	files, errReadDir := os.ReadDir(filepath + "/internal/game/dictionaries/")
	if errReadDir != nil {
		fmt.Printf("%s - errReadFile : %s\n", "printDictionaries", errReadDir)
	}
	var indexFile []string
	for _, file := range files {
		utils.ListAddS(&indexFile, file.Name())
	}
	fmt.Println("Dictionaries :")
	for i, file := range indexFile {
		fmt.Printf("%d. %s\n", i+1, file)
	}
	fmt.Print("\n")
	return indexFile
}

func (Hangman) printMessage(game *Hangman) {
	fmt.Println(game.Message)
	game.Message = ""
}

func (Hangman) makeChoice(game *Hangman) {
	var input string
	for {
		fmt.Print("Make choose : ")
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			input = utils.CheckInput(strings.ToLower(scanner.Text()))
		}
		if len(input) == 0 {
			fmt.Print("Incorrect input\n\n")
		} else {
			break
		}
	}

	if slices.Contains(game.Checked, input) {
		if strings.Contains(game.WordToFind, input) {
			game.Message += fmt.Sprintf("\"%s\" has already been revealed\n", strings.ToUpper(input))
		} else {
			game.Message += fmt.Sprintf("\"%s\" has already been tried\n", strings.ToUpper(input))
		}
	} else if input[0] == '-' {
		game.Status = game.Command(game, input)
	} else if len(input) == 1 {
		if strings.Contains(game.WordToFind, input) {
			var time = 0
			for i, letter := range game.WordToFind {
				if string(letter) == input {
					game.CorrectLetters[i] = true
					time++
				}
			}
			game.Message += fmt.Sprintf("\"%s\" is present %d times in the word\n", strings.ToUpper(input), time)
		} else {
			game.Message += fmt.Sprintf("\"%s\" is not present in the word\n", strings.ToUpper(input))
			game.Attempts--
		}
		utils.ListAddS(&game.Checked, input)
	} else {
		if game.WordToFind == input {
			game.Reveal()
		} else {
			game.Message += fmt.Sprintf("\"%s\" is not the word\n", strings.ToUpper(input))
			game.Attempts -= 2
			utils.ListAddS(&game.Checked, input)
		}
	}
}

func (Hangman) CheckStatus(game *Hangman) {
	if game.Attempts <= 0 {
		game.Attempts = 0
		game.Status = -1
		return
	}

	var correctLetters = 0
	for _, i := range game.CorrectLetters {
		if i == true {
			correctLetters++
		}
	}
	if correctLetters == len(game.WordToFind) {
		game.Status = 1
		return
	}

	if game.Status != 0 {
		return
	}
	game.Status = 0
}

func (game Hangman) Reveal() {
	for i := range game.CorrectLetters {
		game.CorrectLetters[i] = true
	}
}

func (Hangman) Command(game *Hangman, input string) int {
	if input == "-test" {
		game.Message += fmt.Sprintln("Test command")
		return -2
	}

	if len(input) >= 5 && (input == "-save" || input[:6] == "-save ") {
		var saveName string
		if len(input) > 6 {
			saveName = input[6:]
		}
		if game.SaveGame(game, saveName) {
			return 2
		} else {
			return 0
		}
	}

	game.Message += fmt.Sprintln("Unknown command")
	return 0
}

func (Hangman) SaveGame(game *Hangman, saveName string) bool {
	game.Save.fileName = game.Save.saveFileName(saveName)
	if game.Save.fileName != "" {
		game.Save.InitSave(game.Save)
		game.Save.Save(game)
	} else {
		game.Message += "Incorrect save name\n"
		return false
	}
	return true
}

func (game Hangman) endGame() {
	game.printHangman()
	game.printWord()
	fmt.Print("\n")

	switch game.Status {
	case 1:
		fmt.Println("Game won")
		break

	case -1:
		fmt.Println("Game Over")
		game.Reveal()
		fmt.Print("The word was : ")
		game.printWord()
		break

	case -2:
		println("command")
		game.Reveal()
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
		fmt.Println("Game status error (", game.Status, ")")
		break
	}
}

// for web

func (Hangman) CommandWeb(game *Hangman, input string, user *webUser.User) int {
	if input == "-test" {
		game.Message += fmt.Sprintln("Test command")
		return -2
	}

	if len(input) >= 5 && (input == "-save" || input[:6] == "-save ") {
		var saveName string
		if len(input) > 6 {
			saveName = input[6:]
		}
		if game.SaveGameWeb(game, saveName, user) {
			return 2
		} else {
			return 0
		}
	}

	game.Message += fmt.Sprintln("Unknown command")
	return 0
}

func (Hangman) SaveGameWeb(game *Hangman, saveName string, user *webUser.User) bool {
	game.Save.fileName = game.Save.saveFileNameWeb(saveName, user)
	if game.Save.fileName != "" {
		game.Save.InitSave(game.Save)
		game.Save.Save(game)
	} else {
		game.Message += "Incorrect save name\n"
		return false
	}
	return true
}

func (save Save) saveFileNameWeb(saveName string, user *webUser.User) string {
	if saveName != "" {
		save.fileName = utils.SuffixJsonFile(saveName)
		if !save.checkFileNameWeb() {
			return ""
		}
	}
	return /*save.fileName*/ fmt.Sprintf("%s/%s", user.Name, save.fileName)
}

func (save Save) checkFileNameWeb() bool {
	// check if fileName is empty
	if len(save.fileName) <= len(".json") {
		return false
	}

	// check if fileName contain incorrect character
	charErr := "\\/:*?\"<>|"
	for _, i := range charErr {
		if strings.Contains(save.fileName, string(i)) {
			fmt.Printf("the name of the save cannot contain the following characters : %s\n", charErr)
			return false
		}
	}
	return true
}

package game

import (
	"fmt"
	"hangman-web/pkg/utils"
	webUser "hangman-web/web/users"
	"math/rand"
	"os"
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
	User           *webUser.User
}

var filepath, _ = os.Getwd()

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
	game.Save.InitSave(game.Save, game.User)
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
		game.Save.InitSave(game.Save, game.User)
		game.Save.Save(game)
	} else {
		game.Message += "Incorrect save name\n"
		return false
	}
	return true
}

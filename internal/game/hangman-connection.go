package game

import (
	"fmt"
	"hangman-web/pkg/utils"
	"hangman-web/pkg/utils/languages"
	"os"
	"slices"
	"strings"
)

type Web struct {
	Game *Hangman `json:"-"`
	//
	Lang        *languages.Languages
	Difficulty  string `json:"-"`
	SaveCommand map[string]string
	//
	Status           int
	Attempts         map[string]int
	Input            string
	Word             string
	SaveList         []string
	Message          string
	TriedLettersList []string
	TriedLetters     string
	TriedWords       string
	HangmanStatus    int
	HangmanPath      string
	EndGameStr       string
}

func (Web) InitWeb(web *Web, mode int) {
	web.Game = new(Hangman)
	web.Attempts = make(map[string]int)
	web.SaveCommand = make(map[string]string)
	web.TriedLettersList = make([]string, 0)
	web.Game.User = new(User)
	web.Game.Save = new(Save)
	web.UpdateGame(web)
	if mode == 0 {
		errMkdirSaves := os.Mkdir(filepath+"/internal/saves/", os.ModePerm)
		if errMkdirSaves != nil && !strings.Contains(errMkdirSaves.Error(), "already exists") {
			fmt.Printf("%s - errMkdirSave : %s\n", "InitWeb", errMkdirSaves)
		}
		errMkdirUsers := os.Mkdir(filepath+"/web/users/", os.ModePerm)
		if errMkdirUsers != nil && !strings.Contains(errMkdirUsers.Error(), "already exists") {
			fmt.Printf("%s - errMkdirUsers : %s\n", "InitWeb", errMkdirUsers)
		}
	}
}

func (Web) StartGame(web *Web) {
	web.Game.InitGame(web.Game, fmt.Sprintf("%s-%s.txt", web.Lang.Diminutive, web.Difficulty), 10)
	web.Difficulty = ""
	web.UpdateGame(web)
}

func (Web) UpdateGame(web *Web) {
	web.Game.CheckStatus(web.Game)
	web.updateGameValue(web)
	web.updateWord(web)
	web.updateMessage(web)
	web.updateHangman(web)
	web.updateTried(web)
	web.Input = ""
}

func (Web) updateWord(web *Web) {
	var word string
	for i, letter := range web.Game.WordToFind {
		if web.Game.CorrectLetters[i] == true {
			word += strings.ToUpper(string(letter))
		} else {
			word += "_"
		}
		if i != len(web.Game.WordToFind)-1 {
			word += " "
		}
	}
	web.Word = word
}

func (Web) updateTried(web *Web) {
	var letterTried []string
	var wordTried []string

	var alphabet = "abcdefghijklmnopqrstuvwxyz"
	for _, letter := range alphabet {
		if slices.Contains(web.Game.Checked, string(letter)) && !strings.Contains(web.Game.WordToFind, string(letter)) {
			utils.ListAdd(&letterTried, strings.ToUpper(string(letter)))
		}
	}
	for _, word := range web.Game.Checked {
		if len(word) > 1 {
			utils.ListAdd(&wordTried, strings.ToUpper(word))
		}
	}

	var tried string
	if len(letterTried) > 0 {
		for i, l := range letterTried {
			tried += l
			if i != len(letterTried)-1 {
				tried += " "
			}
		}
	}
	web.TriedLetters = tried
	tried = ""

	if len(wordTried) > 0 {
		for i, l := range wordTried {
			tried += l
			if i != len(wordTried)-1 {
				tried += " "
			}
		}
	}
	web.TriedWords = tried
	for _, i := range web.Game.Checked {
		if len(i) == 1 {
			utils.ListAdd(&web.TriedLettersList, i)
		}
	}
}

func (Web) updateGameValue(web *Web) {
	web.Status = web.Game.Status
	web.Attempts["current"] = web.Game.Attempts
	web.Attempts["max"] = web.Game.MaxAttempts
}

func (Web) updateMessage(web *Web) {
	if web.Input != "" {
		web.Message = web.Game.Message
		web.Game.Message = ""
	} else {
		web.Game.Message = ""
		web.Message = ""
	}
}

func (Web) updateHangman(web *Web) {
	web.HangmanStatus = web.Game.MaxAttempts - web.Game.Attempts
	web.HangmanPath = fmt.Sprintf("/resources/hang-%d.png", web.HangmanStatus)
}

func (Web) UpdateSaveList(web *Web) {
	web.Game.Save.initFiles(web.Game.Save, web.Game.User)
	var saveList []string
	for nameFile := range web.Game.Save.SaveFiles {
		utils.ListAdd(&saveList, nameFile)
	}
	web.SaveList = saveList
}

func (Web) MakeChoice(web *Web) {
	var input = utils.CheckInput(web.Input)

	if len(input) == 0 {
		web.Game.Message += web.Lang.Words["hangTxtIncorrectInput"] + "\n"
	} else if slices.Contains(web.Game.Checked, input) {
		if strings.Contains(web.Game.WordToFind, input) {
			web.Game.Message += fmt.Sprintf("\"%s\" %s\n", strings.ToUpper(input), web.Lang.Words["hangTxtAlreadyReveal"])
		} else {
			web.Game.Message += fmt.Sprintf("\"%s\" %s\n", strings.ToUpper(input), web.Lang.Words["hangTxtAlreadyTried"])
		}
	} else if input[0] == '-' {
		web.Game.Status = web.Game.Command(web.Game, input)
	} else if len(input) == 1 {
		if strings.Contains(web.Game.WordToFind, input) {
			var time = 0
			for i, letter := range web.Game.WordToFind {
				if string(letter) == input {
					web.Game.CorrectLetters[i] = true
					time++
				}
			}
			web.Game.Message += fmt.Sprintf("\"%s\" %s %d %s\n", strings.ToUpper(input), web.Lang.Words["hangTxtPresent"], time, web.Lang.Words["hangTxtTime"])
		} else {
			web.Game.Message += fmt.Sprintf("\"%s\" %s\n", strings.ToUpper(input), web.Lang.Words["hangTxtNotPresent"])
			web.Game.Attempts--
		}
		utils.ListAdd(&web.Game.Checked, input)
	} else {
		if web.Game.WordToFind == input {
			web.Game.Reveal()
		} else {
			web.Game.Message += fmt.Sprintf("\"%s\" %s\n", strings.ToUpper(input), web.Lang.Words["hangTxtNotWord"])
			web.Game.Attempts -= 2
			utils.ListAdd(&web.Game.Checked, input)
		}
	}
}

func (web Web) revealWord() string {
	var word string
	for i, letter := range web.Game.WordToFind {
		word += strings.ToUpper(string(letter))
		if i != len(web.Game.WordToFind)-1 {
			word += " "
		}
	}
	return word
}

func (Web) EndGame(web *Web) {
	var output string

	switch web.Game.Status {
	case 1:
		web.Game.User.GamesPlayed++
		web.Game.User.Wins++
		web.Game.User.MaxAttempts += web.Game.MaxAttempts
		web.Game.User.TotAttempts += web.Game.MaxAttempts - web.Game.Attempts

		break

	case -1:
		web.Game.User.GamesPlayed++
		web.Game.User.MaxAttempts += web.Game.MaxAttempts
		web.Game.User.TotAttempts += web.Game.MaxAttempts - web.Game.Attempts

		output += web.revealWord()
		break

	case -2:
		output += fmt.Sprintln(web.Lang.Words["hangCommandTest"])
		output += fmt.Sprintf("%s : %s", web.Lang.Words["defeatTxtWord"], web.revealWord())
		break

	case 2:
		output += fmt.Sprintln(web.Lang.Words["hangEndSaved"])
		break

	case -3:
		output += fmt.Sprintln(web.Lang.Words["hangEndErrorWord"])
		fmt.Println(web.Lang.Words["hangEndErrorWord"])
		break

	default:
		output += fmt.Sprintf("%s (%d)\n", web.Lang.Words["hangEndErrorStatus"], web.Game.Status)
		fmt.Printf("%s (%d)\n", web.Lang.Words["hangEndErrorStatus"], web.Game.Status)
		break
	}

	web.Game.User.SaveUser()
	web.EndGameStr = output
}

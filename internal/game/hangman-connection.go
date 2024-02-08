package game

import (
	"fmt"
	"hangman-web/pkg/utils"
	"hangman-web/pkg/utils/languages"
	webUser "hangman-web/web/users"
	"slices"
	"strings"
)

type Web struct {
	Game *Hangman `json:"-"`
	//
	User        *webUser.User
	Lang        *languages.Languages
	Difficulty  string `json:"-"`
	SaveCommand map[string]string
	//
	Status        int
	Attempts      map[string]int
	Input         string
	Word          string
	SaveList      []string
	Message       string
	TriedLetters  string
	TriedWords    string
	HangmanStatus int
	HangmanPath   string
	EndGameStr    string
}

func (Web) InitWeb(web *Web) {
	web.User = new(webUser.User)
	web.Game = new(Hangman)
	web.Attempts = make(map[string]int)
	web.SaveCommand = make(map[string]string)
	web.Game.Save = new(Save)
	web.Game.Save.InitSave(web.Game.Save)
	web.UpdateGame(web)
}

func (Web) StartGame(web *Web) {
	web.Game.InitGame(web.Game, "words.txt" /*fmt.Sprintf("%s-%s.txt", web.Lang.Diminutive, web.difficulty)*/, 10)
	web.UpdateGame(web)
}

func (Web) UpdateGame(web *Web) {
	web.Game.CheckStatus(web.Game)
	web.updateGameValue(web)
	web.updateWord(web)
	web.updateMessage(web)
	web.updateHangman(web)
	web.updateTried(web)
	web.UpdateSaveList(web)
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
			utils.ListAddS(&letterTried, strings.ToUpper(string(letter)))
		}
	}
	for _, word := range web.Game.Checked {
		if len(word) > 1 {
			utils.ListAddS(&wordTried, strings.ToUpper(word))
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
	var saveList []string
	for nameFile := range web.Game.Save.SaveFiles {
		utils.ListAddS(&saveList, nameFile)
	}
	web.SaveList = saveList
}

func (Web) MakeChoice(web *Web) {
	var input = utils.CheckInput(web.Input)

	if len(input) == 0 {
		web.Game.Message += "Incorrect input\n"
	} else if slices.Contains(web.Game.Checked, input) {
		if strings.Contains(web.Game.WordToFind, input) {
			web.Game.Message += fmt.Sprintf("\"%s\" has already been revealed\n", strings.ToUpper(input))
		} else {
			web.Game.Message += fmt.Sprintf("\"%s\" has already been tried\n", strings.ToUpper(input))
		}
	} else if input[0] == '-' {
		web.Game.Status = web.Game.CommandWeb(web.Game, input, web.User)
	} else if len(input) == 1 {
		if strings.Contains(web.Game.WordToFind, input) {
			var time = 0
			for i, letter := range web.Game.WordToFind {
				if string(letter) == input {
					web.Game.CorrectLetters[i] = true
					time++
				}
			}
			web.Game.Message += fmt.Sprintf("\"%s\" is present %d times in the word\n", strings.ToUpper(input), time)
		} else {
			web.Game.Message += fmt.Sprintf("\"%s\" is not present in the word\n", strings.ToUpper(input))
			web.Game.Attempts--
		}
		utils.ListAddS(&web.Game.Checked, input)
	} else {
		if web.Game.WordToFind == input {
			web.Game.Reveal()
		} else {
			web.Game.Message += fmt.Sprintf("\"%s\" is not the word\n", strings.ToUpper(input))
			web.Game.Attempts -= 2
			utils.ListAddS(&web.Game.Checked, input)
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
		output += "Game won"
		break

	case -1:
		output += fmt.Sprintln("Game Over")
		output += fmt.Sprintf("The word was : %s", web.revealWord())
		break

	case -2:
		output += fmt.Sprintln("command")
		output += fmt.Sprintf("The word was : %s", web.revealWord())
		break

	case 2:
		output += fmt.Sprintln("Game saved")
		break

	case -3:
		output += fmt.Sprintln("Error directory file")
		break

	default:
		output += fmt.Sprintln("Game status error (", web.Game.Status, ")")
		break
	}

	web.EndGameStr = output
}

//
/*
func (Web) CommandWeb(game *hangman.Hangman, input string, user *User) int {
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

func (Web) SaveGameWeb(game *hangman.Hangman, saveName string, user *User) bool {
	game.Save.fileName = game.Save.saveFileNameWeb(saveName)
	if game.Save.fileName != "" {
		game.Save.InitSave(game.Save)
		game.Save.Save(game)
	} else {
		game.Message += "Incorrect save name\n"
		return false
	}
	return true
}

type Save = hangman.Save

func (save Save) saveFileNameWeb(saveName string, user *User) string {
	if saveName != "" {
		save.fileName = utils.SuffixJsonFile(saveName)
		if !save.checkFileNameWeb() {
			return ""
		}
	}
	for save.fileName == "" {
		fmt.Print("Save name : ")
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			save.fileName = utils.SuffixJsonFile(scanner.Text())
		}
		if !save.checkFileNameWeb() {
			save.fileName = ""
		}
	}
	return fmt.Sprintf("/%s/%s", user.Name, save.fileName)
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
*/

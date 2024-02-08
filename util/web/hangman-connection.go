package hangmanWeb

import (
	"fmt"
	"hangman-web/util"
	"hangman-web/util/hangman"
	"hangman-web/util/languages"
	"slices"
	"strings"
)

type Web struct {
	game *hangman.Hangman
	//
	User        *User
	Lang        *languages.Languages
	difficulty  string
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
	EndGame       string
}

func (Web) initWeb(web *Web) {
	web.User = new(User)
	web.game = new(hangman.Hangman)
	web.Attempts = make(map[string]int)
	web.SaveCommand = make(map[string]string)
	web.game.Save = new(hangman.Save)
	web.game.Save.InitSave(web.game.Save)
	web.updateGame(web)
}

func (Web) startGame(web *Web) {
	web.game.InitGame(web.game, "words.txt" /*fmt.Sprintf("%s-%s.txt", web.Lang.Diminutive, web.difficulty)*/, 10)
	web.updateGame(web)
}

func (Web) updateGame(web *Web) {
	web.game.CheckStatus(web.game)
	web.updateGameValue(web)
	web.updateWord(web)
	web.updateMessage(web)
	web.updateHangman(web)
	web.updateTried(web)
	web.updateSaveList(web)
	web.Input = ""
}

func (Web) updateWord(web *Web) {
	var word string
	for i, letter := range web.game.WordToFind {
		if web.game.CorrectLetters[i] == true {
			word += strings.ToUpper(string(letter))
		} else {
			word += "_"
		}
		if i != len(web.game.WordToFind)-1 {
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
		if slices.Contains(web.game.Checked, string(letter)) && !strings.Contains(web.game.WordToFind, string(letter)) {
			util.ListAddS(&letterTried, strings.ToUpper(string(letter)))
		}
	}
	for _, word := range web.game.Checked {
		if len(word) > 1 {
			util.ListAddS(&wordTried, strings.ToUpper(word))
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
	web.Status = web.game.Status
	web.Attempts["current"] = web.game.Attempts
	web.Attempts["max"] = web.game.MaxAttempts
}

func (Web) updateMessage(web *Web) {
	if web.Input != "" {
		web.Message = web.game.Message
		web.game.Message = ""
	} else {
		web.game.Message = ""
		web.Message = ""
	}
}

func (Web) updateHangman(web *Web) {
	web.HangmanStatus = web.game.MaxAttempts - web.game.Attempts
	web.HangmanPath = fmt.Sprintf("/resources/hang-%d.png", web.HangmanStatus)
}

func (Web) updateSaveList(web *Web) {
	var saveList []string
	for nameFile := range web.game.Save.SaveFiles {
		util.ListAddS(&saveList, nameFile)
	}
	web.SaveList = saveList
}

func (Web) makeChoice(web *Web) {
	var input = util.CheckInput(web.Input)

	if len(input) == 0 {
		web.game.Message += "Incorrect input\n"
	} else if slices.Contains(web.game.Checked, input) {
		if strings.Contains(web.game.WordToFind, input) {
			web.game.Message += fmt.Sprintf("\"%s\" has already been revealed\n", strings.ToUpper(input))
		} else {
			web.game.Message += fmt.Sprintf("\"%s\" has already been tried\n", strings.ToUpper(input))
		}
	} else if input[0] == '-' {
		web.game.Status = web.game.CommandWeb(web.game, input /*, web.User*/)
	} else if len(input) == 1 {
		if strings.Contains(web.game.WordToFind, input) {
			var time = 0
			for i, letter := range web.game.WordToFind {
				if string(letter) == input {
					web.game.CorrectLetters[i] = true
					time++
				}
			}
			web.game.Message += fmt.Sprintf("\"%s\" is present %d times in the word\n", strings.ToUpper(input), time)
		} else {
			web.game.Message += fmt.Sprintf("\"%s\" is not present in the word\n", strings.ToUpper(input))
			web.game.Attempts--
		}
		util.ListAddS(&web.game.Checked, input)
	} else {
		if web.game.WordToFind == input {
			web.game.Reveal()
		} else {
			web.game.Message += fmt.Sprintf("\"%s\" is not the word\n", strings.ToUpper(input))
			web.game.Attempts -= 2
			util.ListAddS(&web.game.Checked, input)
		}
	}
}

func (web Web) revealWord() string {
	var word string
	for i, letter := range web.game.WordToFind {
		word += strings.ToUpper(string(letter))
		if i != len(web.game.WordToFind)-1 {
			word += " "
		}
	}
	return word
}

func (Web) endGame(web *Web) {
	var output string

	switch web.game.Status {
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
		output += fmt.Sprintln("Game status error (", web.game.Status, ")")
		break
	}

	web.EndGame = output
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
		save.fileName = util.SuffixJsonFile(saveName)
		if !save.checkFileNameWeb() {
			return ""
		}
	}
	for save.fileName == "" {
		fmt.Print("Save name : ")
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			save.fileName = util.SuffixJsonFile(scanner.Text())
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

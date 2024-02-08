package game

import (
	"bufio"
	"encoding/json"
	"fmt"
	"hangman-web/pkg/utils"
	"io/ioutil"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Save struct {
	fileName  string
	SaveFiles map[string]os.DirEntry `json:"-"`
}

func (Save) Save(game *Hangman) {
	data, errData := json.Marshal(game)
	if errData != nil {
		fmt.Printf("%s - errData : %s\n", "Save", errData)
	}
	fmt.Println(filepath + "/internal/saves/" + game.Save.fileName)
	errWriteFile := ioutil.WriteFile(filepath+"/internal/saves/"+game.Save.fileName, data, 0644)
	if errWriteFile != nil {
		fmt.Printf("%s - errWriteFile : %s\n", "Save", errWriteFile)
	}
	game.Save.initFiles(game.Save)
}

func (Save) InitSave(save *Save) {
	save.initFiles(save)
}

func (Save) initFiles(save *Save) {
	files, errFiles := os.ReadDir(filepath + "/internal/saves/")
	if errFiles != nil {
		fmt.Printf("%s - errFiles : %s\n", "initFiles", errFiles)
	}
	var saveFiles = make(map[string]os.DirEntry)
	for _, file := range files {
		saveFiles[file.Name()] = file
	}
	save.SaveFiles = saveFiles
}

func (save Save) saveFileName(saveName string) string {
	if saveName != "" {
		save.fileName = utils.SuffixJsonFile(saveName)
		if !save.checkFileName() {
			return ""
		}
	}
	for save.fileName == "" {
		fmt.Print("Save name : ")
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			save.fileName = utils.SuffixJsonFile(scanner.Text())
		}
		if !save.checkFileName() {
			save.fileName = ""
		}
	}
	return save.fileName
}

func (save Save) checkFileName() bool {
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

	// check if save already exist
	for _, file := range save.SaveFiles {
		if save.fileName == file.Name() {
			var input string
			for {
				fmt.Print("This save already exist, do you want to crush it ? [y/N] ")
				scanner := bufio.NewScanner(os.Stdin)
				if scanner.Scan() {
					input = strings.ToUpper(scanner.Text())
				}
				fmt.Print("\n")
				if input == "N" || input == "NO" || input == "" {
					return false
				} else if input == "Y" || input == "YES" {
					return true
				} else {
					fmt.Println("Incorrect input")
				}
			}
		}
	}
	return true
}

func (save Save) printFiles() []string {
	var indexFile []string
	for nameFile := range save.SaveFiles {
		utils.ListAddS(&indexFile, nameFile)
	}
	fmt.Println("Saves :")
	for i, file := range indexFile {
		var fileInfo, _ = save.SaveFiles[file].Info()
		fmt.Printf("%d. %s   (%s)\n", i+1, save.SaveFiles[file].Name(), fileInfo.ModTime().Format("15:04:05 02-01-2006"))
	}
	fmt.Print("\n")
	return indexFile
}

func (Save) Start(game *Hangman, saveName string) bool {
	var data []byte
	for {
		if saveName == "" {
			saveName = game.Save.selectSave("")[0]
		}
		if saveName != "exit" {
			var errData error
			data, errData = ioutil.ReadFile(filepath + "/internal/saves/" + saveName)
			if errData != nil {
				fmt.Println(errData)
				fmt.Printf("%s - errData : %s\n", "Start", errData)
			}
			if len(data) > 0 {
				break
			} else {
				fmt.Printf("%s is empty, please select another save\n", saveName)
				game.Save.Delete(game.Save, saveName)
				saveName = ""
			}
		} else {
			return false
		}
		fmt.Print("\n")
	}

	errUnmarshal := json.Unmarshal(data, game)
	if errUnmarshal != nil {
		fmt.Printf("%s - errUnmarshal : %s\n", "Start", errUnmarshal)
	}
	game.Save.InitSave(game.Save)
	return true
}

func (save Save) selectSave(msg string) []string {
	var indexFile []string
	var input []string

	for {
		indexFile = save.printFiles()
		fmt.Print("Select save (0 for exit)" + msg + " : ")
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			input = strings.Split(scanner.Text(), " ")
		}
		if len(input[0]) == 0 {
			input[0] = ""
		} else if i, err := strconv.Atoi(input[0]); err == nil {
			if !(0 <= i && i <= len(indexFile)) {
				fmt.Printf("Selected out of range, please select beetween 1-%d\n", len(indexFile))
				input[0] = ""
			} else {
				if i == 0 {
					fmt.Println("Exit")
					return []string{"exit", ""}
				}
				input[0] = indexFile[i-1]
			}
		} else {
			if input[0] == "exit" {
				fmt.Println("Exit")
				return []string{"exit", ""}
			}
			input[0] = utils.SuffixJsonFile(input[0])
			if !slices.Contains(indexFile, input[0]) {
				fmt.Printf("%s doesn't exist\n", input)
				input[0] = ""
			}
		}
		if input[0] != "" {
			break
		} else {
			fmt.Println("Incorrect input")
		}
		fmt.Print("\n")
	}
	if len(input) == 1 {
		utils.ListAddS(&input, "")
	}
	return input
}

func (Save) manage(game *Hangman) bool {
	var selectedSave = game.Save.selectSave("(add -d for delete, -l for load)")
	var saveName, command = selectedSave[0], selectedSave[1]
	if saveName != "exit" {
		if command == "" {
			var input int
			fmt.Println("No command select")
			for {
				fmt.Print("\nWhat do you want to do ?\n1 : Load\n2 : Delete\nCommand : ")
				scanner := bufio.NewScanner(os.Stdin)
				if scanner.Scan() {
					input, _ = strconv.Atoi(scanner.Text())
				}
				switch input {
				case 1:
					command = "-l"
					break

				case 2:
					command = "-d"
					break

				default:
					fmt.Println("Incorrect input, please enter a number between 1-2")
					break
				}
				fmt.Print("\n")
				if command != "" {
					break
				}
			}
		}
		if command == "-d" {
			game.Save.Delete(game.Save, saveName)
			return false
		} else if command == "-l" {
			return game.Save.Start(game, saveName)
		} else {
			fmt.Println("Incorrect save command")
		}
	}
	return false
}

func (Save) Delete(save *Save, fileName string) {
	if fileName != "" {
		errRemove := os.Remove(filepath + "/internal/saves/" + fileName)
		if errRemove != nil {
			fmt.Printf("%s - errRemove : %s\n", "Delete", errRemove)
		}
	}
	save.initFiles(save)
	fmt.Printf("%s deleted\n", fileName)
}

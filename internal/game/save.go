package game

import (
	"bufio"
	"encoding/json"
	"fmt"
	"hangman-web/pkg/utils"
	web "hangman-web/web/users"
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
	errWriteFile := ioutil.WriteFile(fmt.Sprintf("%s/internal/saves/%s/%s", filepath, game.User.Name, game.Save.fileName), data, 0644)
	if errWriteFile != nil {
		fmt.Printf("%s - errWriteFile : %s\n", "Save", errWriteFile)
	}
	game.Save.initFiles(game.Save, game.User)
}

func (Save) InitSave(save *Save, user *web.User) {
	save.initFiles(save, user)
}

func (Save) initFiles(save *Save, user *web.User) {
	files, errFiles := os.ReadDir(fmt.Sprintf("%s/internal/saves/%s/", filepath, user.Name))
	if errFiles != nil {
		fmt.Printf("%s - errFiles : %s\n", "initFiles", errFiles)
	}
	var saveFiles = make(map[string]os.DirEntry)
	for _, file := range files {
		saveFiles[file.Name()] = file
	}
	save.SaveFiles = saveFiles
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
			data, errData = ioutil.ReadFile(fmt.Sprintf("%s/internal/saves/%s/%s", filepath, game.User.Name, saveName))
			if errData != nil {
				fmt.Printf("%s - errData : %s\n", "Start", errData)
			}
			if len(data) > 0 {
				break
			} else {
				fmt.Printf("%s is empty, please select another save\n", saveName)
				game.Save.Delete(game.Save, game.User, saveName)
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
	game.Save.InitSave(game.Save, game.User)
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

func (Save) Delete(save *Save, user *web.User, fileName string) {
	if fileName != "" {
		errRemove := os.Remove(filepath + "/internal/saves/" + fileName)
		if errRemove != nil {
			fmt.Printf("%s - errRemove : %s\n", "Delete", errRemove)
		}
	}
	save.initFiles(save, user)
	fmt.Printf("%s deleted\n", fileName)
}

func (save Save) saveFileName(saveName string) string {
	if saveName != "" {
		save.fileName = utils.SuffixJsonFile(saveName)
		if !save.checkFileName() {
			return ""
		}
	}
	return save.fileName /*fmt.Sprintf("%s/%s", user.Name, save.fileName)*/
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
	return true
}

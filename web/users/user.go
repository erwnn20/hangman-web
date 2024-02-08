package web

import (
	"encoding/json"
	"fmt"
	"hangman-web/pkg/utils"
	"io/ioutil"
	"os"
	"strings"
)

var filepath, _ = os.Getwd()

type User struct {
	Name        string
	GamesPlayed int
	Wins        int
	WinRate     float32
	Loses       int
	LoseRate    float32
	MaxAttempts int
	TotAttempts int
	MoyAttempts float32
}

func newUser(userName string, userList map[string]*User) *User {
	var userTemp = User{
		Name:        userName,
		GamesPlayed: 0,
		Wins:        0,
		TotAttempts: 0,
	}
	//userTemp.updateStats(&userTemp)
	userTemp.addUserList(&userTemp, userList)
	saveUserList(userList)
	UpdateUserList(userList)
	userTemp.mkUserSaveDir(&userTemp)
	return &userTemp
}

func (User) mkUserSaveDir(user *User) {
	errMkdir := os.Mkdir(filepath+"/internal/saves/"+user.Name, os.ModePerm)
	if errMkdir != nil {
		fmt.Printf("%s - errMkdir : %s\n", "mkUserSaveDir", errMkdir)
	}
}

func (User) updateStats(user *User) {
	user.WinRate = float32(user.Wins) / float32(user.GamesPlayed)
	user.Loses = user.GamesPlayed
	user.LoseRate = float32(user.Loses) / float32(user.GamesPlayed)
	user.MoyAttempts = float32(user.TotAttempts) / float32(user.MaxAttempts)
}

func UpdateUserList(userList map[string]*User) {
	files, errDir := ioutil.ReadDir(filepath + "/web/users/")
	if errDir != nil {
		fmt.Printf("%s - errDir : %s\n", "UpdateUserList", errDir)
	}
	for _, f := range files {
		var userTemp User
		if strings.HasSuffix(f.Name(), ".json") {
			dataFile, errFile := ioutil.ReadFile(filepath + "/web/users/" + f.Name())
			if errFile != nil {
				fmt.Printf("%s - errFile : %s\n", "UpdateUserList", errFile)
			}
			errUnmarshal := json.Unmarshal(dataFile, &userTemp)
			if errUnmarshal != nil {
				fmt.Printf("%s - errUnmarshal : %s\n", "UpdateUserList", errUnmarshal)
			}
			//userTemp.updateStats(&userTemp)
			userList[userTemp.Name] = &userTemp
		}
	}
}

func (User) InitCurrentUser(userName string, userList map[string]*User) *User {
	for name := range userList {
		if name == userName {
			return userList[userName]
		}
	}
	user := newUser(userName, userList)
	return user
}

func (user User) saveUser() {
	data, errMarshal := json.Marshal(user)
	if errMarshal != nil {
		fmt.Printf("%s - errMarshal : %s\n", "saveUser", errMarshal)
	}
	fileName := utils.SuffixJsonFile(user.Name)
	_ = ioutil.WriteFile(filepath+"/web/users/"+fileName, data, 0644)
}

func (User) addUserList(user *User, userList map[string]*User) {
	userList[user.Name] = user
}

func saveUserList(userList map[string]*User) {
	for _, u := range userList {
		u.saveUser()
	}
}

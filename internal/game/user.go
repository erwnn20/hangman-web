package game

import (
	"encoding/json"
	"fmt"
	"hangman-web/pkg/utils"
	"hangman-web/pkg/utils/languages"
	"io/ioutil"
	"os"
	"sort"
	"strings"
)

type User struct {
	Name        string
	GamesPlayed int
	Wins        int
	WinRate     float64 `json:"-"`
	Loses       int     `json:"-"`
	LoseRate    float64 `json:"-"`
	MaxAttempts int
	TotAttempts int
	MoyAttempts float64 `json:"-"`
	Lang        *languages.Languages
}

func newUser(userName string, userList map[string]*User) *User {
	var userTemp = User{
		Name:        userName,
		GamesPlayed: 0,
		Wins:        0,
		TotAttempts: 0,
		MaxAttempts: 0,
		Lang:        &languages.English,
	}
	userTemp.updateStats(&userTemp)
	userTemp.addUserList(&userTemp, userList)
	saveUserList(userList)
	userList = UpdateUserList()
	userTemp.mkUserSaveDir(&userTemp)
	return &userTemp
}

func (User) mkUserSaveDir(user *User) {
	errMkdir := os.Mkdir(filepath+"/internal/saves/"+user.Name, os.ModePerm)
	if errMkdir != nil && !strings.Contains(errMkdir.Error(), "already exists") {
		fmt.Printf("%s - errMkdir : %s\n", "mkUserSaveDir", errMkdir)
	}
}

func (User) updateStats(user *User) {
	user.Loses = user.GamesPlayed - user.Wins
	if user.GamesPlayed > 0 {
		user.WinRate = utils.ToFixed((float64(user.Wins)/float64(user.GamesPlayed))*100, 2)
		user.LoseRate = utils.ToFixed((float64(user.Loses)/float64(user.GamesPlayed))*100, 2)
	}
	if user.MaxAttempts > 0 {
		user.MoyAttempts = utils.ToFixed((float64(user.TotAttempts)/float64(user.MaxAttempts))*10, 2)
	}
}

func UpdateUserList() map[string]*User {
	var tempList = make(map[string]*User)
	files, errDir := ioutil.ReadDir(filepath + "/web/users/")
	if errDir != nil {
		fmt.Printf("%s - errDir : %s\n", "UpdateUserList", errDir)
	}
	for _, f := range files {
		var userTemp User
		if len(f.Name()) > 5 && strings.HasSuffix(f.Name(), ".json") {
			dataFile, errFile := ioutil.ReadFile(filepath + "/web/users/" + f.Name())
			if errFile != nil {
				fmt.Printf("%s - errFile : %s\n", "UpdateUserList", errFile)
			}
			errUnmarshal := json.Unmarshal(dataFile, &userTemp)
			if errUnmarshal != nil {
				fmt.Printf("%s - errUnmarshal : %s\n", "UpdateUserList", errUnmarshal)
			}
			userTemp.updateStats(&userTemp)
			tempList[userTemp.Name] = &userTemp
		} else {
			errRemove := os.Remove(filepath + "/web/users/" + f.Name())
			if errRemove != nil {
				fmt.Printf("%s - errUnmarshal : %s\n", "UpdateUserList", errRemove)
			}
		}
	}
	return tempList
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

func (user User) SaveUser() {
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
		u.SaveUser()
	}
}

func SortUserList(userList map[string]*User) []*User {
	var userArray []*User
	for _, user := range userList {
		user.updateStats(user)
		userArray = append(userArray, user)
	}

	sort.Slice(userArray, func(i, j int) bool {
		if userArray[i].Wins == userArray[j].Wins {
			if userArray[i].WinRate == userArray[j].WinRate {
				return userArray[i].MoyAttempts < userArray[j].MoyAttempts
			}
			return userArray[i].WinRate > userArray[j].WinRate
		}
		return userArray[i].Wins > userArray[j].Wins
	})

	return userArray
}

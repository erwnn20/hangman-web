package handler

import (
	"fmt"
	hangman "hangman-web/internal/game"
	"hangman-web/pkg/utils"
	"hangman-web/pkg/utils/languages"
	"hangman-web/web/users"
	"html/template"
	"net/http"
	"os"
	"slices"
	"strings"
)

type Page struct {
	Lang     *languages.Languages
	GameWeb  *hangman.Web
	dataInit bool
	saveName string
	UserList map[string]*web.User
}

var data = Page{
	GameWeb:  new(hangman.Web),
	dataInit: false,
	Lang:     &languages.English,
	UserList: make(map[string]*web.User),
}

var (
	//paths
	filepath, _ = os.Getwd()

	exitPath = "/exit/"

	userPath      = "/"
	userInputPath = "/user-input/"

	homePath      = "/home/"
	homeInputPath = "/home-input/"

	difficultyPath      = "/diff/"
	difficultyInputPath = "/diff-input/"

	scoreboardInputPath = "/scoreboard-input/"
	scoreboardPath      = "/scoreboard/"

	gamePath        = "/hangman/"
	gameInputPath   = "/game-input/"
	gameButtonsPath = "/game-buttons/"
	newGamePath     = "/newGame/"

	victoryPath = "/victory/"
	defeatPath  = "/defeat/"
	endGamePath = "/endGame/"

	savePageInputPath = "/savePage-input/"
	savePagePath      = "/savePage/"

	langInputPath = "/lang-input/"
	langPath      = "/lang/"

	errorInputPath = "/error-input/"
	errorPath      = "/error/"
)

func Play() {
	fmt.Println("server lunch")

	data.GameWeb.Lang = data.Lang
	data.GameWeb.InitWeb(data.GameWeb)

	http.HandleFunc(exitPath, exit)

	http.HandleFunc(userInputPath, userInput)
	http.HandleFunc(userPath, user)

	http.HandleFunc(homeInputPath, homeInput)
	http.HandleFunc(homePath, home)

	if !data.dataInit {
		data.GameWeb.Difficulty = ""
		http.HandleFunc(difficultyInputPath, difficultyInput)
		http.HandleFunc(difficultyPath, difficulty)
	}

	http.HandleFunc(scoreboardInputPath, scoreboardInput)
	http.HandleFunc(scoreboardPath, scoreboard)

	http.HandleFunc(newGamePath, newGame)
	http.HandleFunc(gameInputPath, gameInput)
	http.HandleFunc(gameButtonsPath, gameButtons)
	http.HandleFunc(gamePath, game)

	http.HandleFunc(victoryPath, victory)
	http.HandleFunc(defeatPath, defeat)
	http.HandleFunc(endGamePath, endGame)

	http.HandleFunc(savePageInputPath, savePageInput)
	http.HandleFunc(savePagePath, savePage)

	http.HandleFunc(langInputPath, langInput)
	http.HandleFunc(langPath, lang)

	http.HandleFunc(errorInputPath, errorInput)
	http.HandleFunc(errorPath, errorWeb)

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(filepath+"/web/assets"))))
	http.Handle("/scripts/", http.StripPrefix("/scripts/", http.FileServer(http.Dir(filepath+"/web/scripts"))))
	http.Handle("/resources/", http.StripPrefix("/resources/", http.FileServer(http.Dir(filepath+"/internal/img"))))

	errListenAndServe := http.ListenAndServe("localhost:8080", nil)
	if errListenAndServe != nil {
		fmt.Printf("%s - errListenAndServe : %s\n", "Play", errListenAndServe)
		return
	}
}

func exit(w http.ResponseWriter, r *http.Request) {
	if r.FormValue("exit-btn") == "exit" {
		http.Redirect(w, r, homePath, http.StatusSeeOther)
	}
}

func userInput(w http.ResponseWriter, r *http.Request) {
	userName := r.FormValue("userName")
	var path = userPath
	if userName != "" {
		data.GameWeb.Game.User = data.GameWeb.Game.User.InitCurrentUser(userName, data.UserList)
		path = homePath
	}

	http.Redirect(w, r, path, http.StatusSeeOther)
}

func user(w http.ResponseWriter, _ *http.Request) {
	data.UserList = web.UpdateUserList()
	renderTemplate(w, "user", data)
}

func homeInput(w http.ResponseWriter, r *http.Request) {
	input := r.FormValue("btn")
	var path = errorPath

	if input == "play" {
		path = difficultyPath
	}
	if input == "saves" {
		path = savePagePath
	}
	if input == "lang" {
		path = langPath
	}
	if input == "scoreboard" {
		path = scoreboardPath
	}

	if input == "user" {
		path = userPath
	}

	http.Redirect(w, r, path, http.StatusSeeOther)
}

func home(w http.ResponseWriter, _ *http.Request) {
	renderTemplate(w, "index", data)
}

func difficultyInput(w http.ResponseWriter, r *http.Request) {
	data.GameWeb.Difficulty = r.FormValue("btn")
	http.Redirect(w, r, difficultyPath, http.StatusSeeOther)
}

func difficulty(w http.ResponseWriter, r *http.Request) {
	if data.GameWeb.Difficulty != "" && !data.dataInit {
		data.GameWeb.Lang = data.Lang
		data.GameWeb.StartGame(data.GameWeb)
		//data.dataInit = true
		http.Redirect(w, r, gamePath, http.StatusSeeOther)
	}
	renderTemplate(w, "difficulty", data.Lang)
}

func scoreboardInput(w http.ResponseWriter, r *http.Request) {
	var path = scoreboardPath
	input := r.FormValue("btn")
	if input == "exit" {
		path = homePath
	}

	http.Redirect(w, r, path, http.StatusSeeOther)
}

func scoreboard(w http.ResponseWriter, _ *http.Request) {
	type Page struct {
		UserList []*web.User
		Lang     *languages.Languages
	}

	var pageData = Page{
		UserList: web.SortUserList(data.UserList),
		Lang:     data.Lang,
	}

	renderTemplate(w, "scoreboard", pageData)
}

func newGame(w http.ResponseWriter, r *http.Request) {
	input := r.FormValue("btn")
	var path = errorPath
	if input == "newGame" {
		data.dataInit = false
		data.GameWeb.Difficulty = ""
		path = difficultyPath
	}
	if input == "exit" {
		data.dataInit = false
		data.GameWeb.Difficulty = ""
		path = homePath
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}

func gameInput(w http.ResponseWriter, r *http.Request) {
	data.GameWeb.Input = strings.ToLower(r.FormValue("text"))
	if strings.HasPrefix(data.GameWeb.Input, "-save") {
		data.GameWeb.SaveCommand["save"] = "-save"
		data.GameWeb.Input = ""
	}
	http.Redirect(w, r, gamePath, http.StatusSeeOther)
}

func gameButtons(w http.ResponseWriter, r *http.Request) {
	crush := r.FormValue("crush")
	data.GameWeb.SaveCommand["save"] = r.FormValue("btn")
	data.GameWeb.SaveCommand["error"] = ""
	saveName := r.FormValue("saveName")
	if saveName != "" {
		data.saveName = saveName
		if !slices.Contains(data.GameWeb.SaveList, utils.SuffixJsonFile(saveName)) {
			data.GameWeb.Input = fmt.Sprintf("-save %s", saveName)
			data.GameWeb.SaveCommand["error"] = ""
		} else {
			data.GameWeb.SaveCommand["save"] = ""
			data.GameWeb.SaveCommand["error"] = "1"
		}
	} else if crush == "crush" {
		data.GameWeb.Input = fmt.Sprintf("-save %s", data.saveName)
		data.GameWeb.SaveCommand["error"] = ""
	}
	http.Redirect(w, r, gamePath, http.StatusSeeOther)
}

func game(w http.ResponseWriter, r *http.Request) {

	data.GameWeb.MakeChoice(data.GameWeb)
	data.GameWeb.UpdateGame(data.GameWeb)

	if data.GameWeb.Status != 0 {
		data.GameWeb.EndGame(data.GameWeb)
		var path = endGamePath
		if data.GameWeb.Status == 1 {
			path = victoryPath
		} else if data.GameWeb.Status == -1 {
			path = defeatPath
		}

		http.Redirect(w, r, path, http.StatusSeeOther)
	}

	renderTemplate(w, "game", data.GameWeb)
}

func victory(w http.ResponseWriter, _ *http.Request) {
	renderTemplate(w, "victory", data.GameWeb)
}

func defeat(w http.ResponseWriter, _ *http.Request) {
	renderTemplate(w, "defeat", data.GameWeb)
}

func endGame(w http.ResponseWriter, _ *http.Request) {
	renderTemplate(w, "endGame", data.GameWeb)
}

func savePageInput(w http.ResponseWriter, r *http.Request) {
	load := r.FormValue("load")
	del := r.FormValue("del")
	var path = savePagePath
	if load != "" {
		if data.GameWeb.Game.Save.Start(data.GameWeb.Game, load) {
			data.GameWeb.UpdateGame(data.GameWeb)
			path = gamePath
		}
	}
	if del != "" {
		data.GameWeb.Game.Save.Delete(data.GameWeb.Game.Save, data.GameWeb.Game.User, del)
	}

	input := r.FormValue("btn")
	if input == "exit" {
		path = homePath
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}

func savePage(w http.ResponseWriter, _ *http.Request) {
	data.GameWeb.UpdateSaveList(data.GameWeb)

	type Page struct {
		SaveName string
		GameWeb  hangman.Web
		Lang     *languages.Languages
	}

	type sendData struct {
		SavePage []Page
		Lang     *languages.Languages
	}

	var output = sendData{
		Lang: data.Lang,
	}
	var temp Page

	for _, save := range data.GameWeb.SaveList {
		temp.SaveName = save
		temp.Lang = output.Lang
		temp.GameWeb.InitWeb(&temp.GameWeb)
		temp.GameWeb.Game.User = data.GameWeb.Game.User
		temp.GameWeb.Game.Save.Start(temp.GameWeb.Game, save)
		temp.GameWeb.UpdateGame(&temp.GameWeb)
		output.SavePage = append(output.SavePage, temp)
	}

	renderTemplate(w, "save", output)
}

func langInput(w http.ResponseWriter, r *http.Request) {
	input := r.FormValue("btn")
	var path = langPath

	if input == "eng" {
		data.Lang = &languages.English
	}
	if input == "fra" {
		data.Lang = &languages.French
	}
	if input == "esp" {
		data.Lang = &languages.Spanish
	}

	if input == "exit" {
		path = homePath
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}

func lang(w http.ResponseWriter, _ *http.Request) {
	renderTemplate(w, "lang", data.Lang)
}

func errorInput(w http.ResponseWriter, r *http.Request) {
	input := r.FormValue("btn")
	var path = errorPath
	if input == "exit" {
		data.dataInit = false
		data.GameWeb.Difficulty = ""
		path = homePath
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}

func errorWeb(w http.ResponseWriter, _ *http.Request) {
	renderTemplate(w, "error", data.Lang)
}

func renderTemplate(writer http.ResponseWriter, file string, datas interface{}) {
	tmpl, errParseGlob := template.ParseGlob(filepath + "/web/templates/*html")
	if errParseGlob != nil {
		http.Error(writer, errParseGlob.Error(), http.StatusInternalServerError)
		fmt.Printf("%s - errParseGlob : %s\n", "renderTemplate", errParseGlob)
		return
	}
	_ = tmpl.ExecuteTemplate(writer, file, datas)
}

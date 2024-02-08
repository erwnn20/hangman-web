package hangmanWeb

import (
	"fmt"
	"hangman-web/util"
	"hangman-web/util/languages"
	"html/template"
	"net/http"
	"os"
	"slices"
	"strings"
)

type Page struct {
	Lang     *languages.Languages
	GameWeb  *Web
	dataInit bool
	saveName string
	UserList map[string]*User
}

var data = Page{
	GameWeb:  new(Web),
	dataInit: false,
	Lang:     &languages.English,
	UserList: make(map[string]*User),
}

var (
	// paths
	userPath      = "/"
	userInputPath = "/user-input/"

	homePath      = "/home/"
	homeInputPath = "/home-input/"

	difficultyPath      = "/diff/"
	difficultyInputPath = "/diff-input/"

	gamePath        = "/hangman/"
	gameInputPath   = "/game-input/"
	gameButtonsPath = "/game-buttons/"
	newGamePath     = "/newGame/"

	savePageInputPath = "/savePage-input/"
	savePagePath      = "/savePage/"

	langInputPath = "/lang-input/"
	langPath      = "/lang/"

	errorInputPath = "/error-input/"
	errorPath      = "/error/"
)

func Play() {
	updateUserList(data.UserList)

	data.GameWeb.Lang = data.Lang
	data.GameWeb.initWeb(data.GameWeb)
	fmt.Println("serveur lancé")

	http.HandleFunc(userInputPath, userInput)
	http.HandleFunc(userPath, user)

	http.HandleFunc(homeInputPath, homeInput)
	http.HandleFunc(homePath, home)

	if !data.dataInit {
		data.GameWeb.difficulty = ""
		http.HandleFunc(difficultyInputPath, difficultyInput)
		http.HandleFunc(difficultyPath, difficulty)
	}

	http.HandleFunc(newGamePath, newGame)
	http.HandleFunc(gameInputPath, gameInput)
	http.HandleFunc(gameButtonsPath, gameButtons)
	http.HandleFunc(gamePath, game)

	http.HandleFunc(savePageInputPath, savePageInput)
	http.HandleFunc(savePagePath, savePage)

	http.HandleFunc(langInputPath, langInput)
	http.HandleFunc(langPath, lang)

	http.HandleFunc(errorInputPath, errorInput)
	http.HandleFunc(errorPath, errorWeb)

	rootDir, _ := os.Getwd()
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(rootDir+"/util/assets"))))
	http.Handle("/resources/", http.StripPrefix("/resources/", http.FileServer(http.Dir(rootDir+"/util/img"))))

	err := http.ListenAndServe("localhost:8080", nil)
	if err != nil {
		fmt.Println(err)
		return
	}

	/*
		with js
		http.HandleFunc("/connws/", connWs)
		http.HandleFunc("/", render)
	*/
}

func userInput(w http.ResponseWriter, r *http.Request) {
	userName := r.FormValue("userName")
	fmt.Println(userName)

	data.GameWeb.User = data.GameWeb.User.initCurrentUser(userName, data.UserList)

	http.Redirect(w, r, homePath, http.StatusSeeOther)
}

func user(w http.ResponseWriter, _ *http.Request) {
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

	if input == "user" {
		path = userPath
	}

	http.Redirect(w, r, path, http.StatusSeeOther)
}

func home(w http.ResponseWriter, _ *http.Request) {
	renderTemplate(w, "home", data)
}

func difficultyInput(w http.ResponseWriter, r *http.Request) {
	data.GameWeb.difficulty = r.FormValue("btn")
	http.Redirect(w, r, difficultyPath, http.StatusSeeOther)
}

func difficulty(w http.ResponseWriter, r *http.Request) {
	if data.GameWeb.difficulty != "" && !data.dataInit {
		data.GameWeb.Lang = data.Lang
		data.GameWeb.startGame(data.GameWeb)
		data.dataInit = true
		http.Redirect(w, r, gamePath, http.StatusSeeOther)
	}
	renderTemplate(w, "difficulty", data.Lang)
}

func newGame(w http.ResponseWriter, r *http.Request) {
	input := r.FormValue("btn")
	var path = errorPath
	if input == "newGame" {
		data.dataInit = false
		data.GameWeb.difficulty = ""
		path = difficultyPath
	}
	if input == "exit" {
		data.dataInit = false
		data.GameWeb.difficulty = ""
		path = homePath
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}

func gameInput(w http.ResponseWriter, r *http.Request) {
	data.GameWeb.Input = r.FormValue("text")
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
		if !slices.Contains(data.GameWeb.SaveList, util.SuffixJsonFile(saveName)) {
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

func game(w http.ResponseWriter, _ *http.Request) {

	data.GameWeb.makeChoice(data.GameWeb)
	data.GameWeb.updateGame(data.GameWeb)

	if data.GameWeb.Status != 0 {
		data.GameWeb.endGame(data.GameWeb)
	}

	renderTemplate(w, "hangman", data.GameWeb)
}

func savePageInput(w http.ResponseWriter, r *http.Request) {
	load := r.FormValue("load")
	del := r.FormValue("del")
	var path = savePagePath
	if load != "" {
		if data.GameWeb.game.Save.Start(data.GameWeb.game, load) {
			data.GameWeb.updateGame(data.GameWeb)
			path = gamePath
		}
	}
	if del != "" {
		data.GameWeb.game.Save.Delete(data.GameWeb.game.Save, del)
	}

	input := r.FormValue("btn")
	if input == "exit" {
		path = homePath
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}

func savePage(w http.ResponseWriter, _ *http.Request) {
	data.GameWeb.updateSaveList(data.GameWeb)

	type Page struct {
		SaveName string
		Game     Web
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
		temp.Game.initWeb(&temp.Game)
		temp.Game.game.Save.Start(temp.Game.game, save)
		temp.Game.updateGame(&temp.Game)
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
		data.GameWeb.difficulty = ""
		path = homePath
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}

func errorWeb(w http.ResponseWriter, _ *http.Request) {
	renderTemplate(w, "error", data.Lang)
}

func renderTemplate(writer http.ResponseWriter, file string, datas interface{}) {
	rootDir, _ := os.Getwd()
	tmpl, err := template.ParseGlob(rootDir + "/util/templates/*html")
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}
	_ = tmpl.ExecuteTemplate(writer, file, datas)
}

/*
func connWs(w http.ResponseWriter, r *http.Request) {
	var upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer ws.Close()

	data := Web{}
	data.initWeb(&data)

	for {
		errSend := websocket.WriteJSON(ws, &data)
		if errSend != nil {
			fmt.Println(errSend)
			break
		}
		data.Game.Message = ""

		errReceive := websocket.ReadJSON(ws, &data)
		if errReceive != nil {
			fmt.Println(errReceive)
			break
		}

		data.makeChoice(&data)
		data.updateGame(&data)

		if data.Game.Status != 0 {
			data.endGame(&data)
		}
	}
	_ = ws.Close()
}

func render(writer http.ResponseWriter, _ *http.Request) {
	renderTemplate(writer, "index", nil)
}
*/

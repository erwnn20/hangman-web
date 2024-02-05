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
	gameWeb  *Web
	dataInit bool
	saveName string
	Lang     *languages.Languages
}

var data = Page{
	gameWeb:  new(Web),
	dataInit: false,
	Lang:     &languages.English,
}

var (
	// paths
	homePath      = "/"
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
	data.gameWeb.Lang = data.Lang
	data.gameWeb.initWeb(data.gameWeb)
	fmt.Println("serveur lancé")

	// with js
	//http.HandleFunc("/connws/", connWs)
	//http.HandleFunc("/", render)

	http.HandleFunc(homeInputPath, homeInput)
	http.HandleFunc(homePath, home)

	if !data.dataInit {
		data.gameWeb.difficulty = ""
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

	http.Redirect(w, r, path, http.StatusSeeOther)
}

func home(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "home", nil)
}

func difficultyInput(w http.ResponseWriter, r *http.Request) {
	data.gameWeb.difficulty = r.FormValue("btn")
	http.Redirect(w, r, difficultyPath, http.StatusSeeOther)
}

func difficulty(w http.ResponseWriter, r *http.Request) {
	if data.gameWeb.difficulty != "" && !data.dataInit {
		data.gameWeb.Lang = data.Lang
		data.gameWeb.startGame(data.gameWeb)
		data.dataInit = true
		http.Redirect(w, r, gamePath, http.StatusSeeOther)
	}
	renderTemplate(w, "difficulty", nil)
}

func newGame(w http.ResponseWriter, r *http.Request) {
	input := r.FormValue("btn")
	var path = errorPath
	if input == "newGame" {
		data.dataInit = false
		data.gameWeb.difficulty = ""
		path = difficultyPath
	}
	if input == "exit" {
		data.dataInit = false
		data.gameWeb.difficulty = ""
		path = homePath
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}

func gameInput(w http.ResponseWriter, r *http.Request) {
	data.gameWeb.Input = r.FormValue("text")
	if strings.HasPrefix(data.gameWeb.Input, "-save") {
		data.gameWeb.SaveCommand["save"] = "-save"
		data.gameWeb.Input = ""
	}
	http.Redirect(w, r, gamePath, http.StatusSeeOther)
}

func gameButtons(w http.ResponseWriter, r *http.Request) {
	crush := r.FormValue("crush")
	data.gameWeb.SaveCommand["save"] = r.FormValue("btn")
	data.gameWeb.SaveCommand["error"] = ""
	saveName := r.FormValue("saveName")
	if saveName != "" {
		data.saveName = saveName
		if !slices.Contains(data.gameWeb.SaveList, util.SuffixTxtFile(saveName)) {
			data.gameWeb.Input = fmt.Sprintf("-save %s", saveName)
			data.gameWeb.SaveCommand["error"] = ""
		} else {
			data.gameWeb.SaveCommand["save"] = ""
			data.gameWeb.SaveCommand["error"] = "1"
		}
	} else if crush == "crush" {
		data.gameWeb.Input = fmt.Sprintf("-save %s", data.saveName)
		data.gameWeb.SaveCommand["error"] = ""
	}
	http.Redirect(w, r, gamePath, http.StatusSeeOther)
}

func game(w http.ResponseWriter, _ *http.Request) {

	data.gameWeb.makeChoice(data.gameWeb)
	data.gameWeb.updateGame(data.gameWeb)

	if data.gameWeb.Status != 0 {
		data.gameWeb.endGame(data.gameWeb)
	}

	renderTemplate(w, "hangman", data.gameWeb)
}

func savePageInput(w http.ResponseWriter, r *http.Request) {
	load := r.FormValue("load")
	del := r.FormValue("del")
	var path = savePagePath
	if load != "" {
		if data.gameWeb.game.Save.Start(data.gameWeb.game, load) {
			data.gameWeb.updateGame(data.gameWeb)
			path = gamePath
		}
	}
	if del != "" {
		data.gameWeb.game.Save.Delete(data.gameWeb.game.Save, del)
	}

	input := r.FormValue("btn")
	if input == "exit" {
		path = homePath
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}

func savePage(w http.ResponseWriter, r *http.Request) {
	data.gameWeb.updateSaveList(data.gameWeb)

	type Page struct {
		SaveName string
		Game     Web
	}

	var savepage []Page
	var temp Page

	for _, save := range data.gameWeb.SaveList {
		temp.SaveName = save
		temp.Game.initWeb(&temp.Game)
		temp.Game.game.Save.Start(temp.Game.game, save)
		temp.Game.updateGame(&temp.Game)
		savepage = append(savepage, temp)
	}

	renderTemplate(w, "save", savepage)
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

func lang(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "lang", data)
}

func errorInput(w http.ResponseWriter, r *http.Request) {
	input := r.FormValue("btn")
	var path = errorPath
	if input == "exit" {
		data.dataInit = false
		data.gameWeb.difficulty = ""
		path = homePath
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}

func errorWeb(w http.ResponseWriter, _ *http.Request) {
	renderTemplate(w, "error", nil)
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

// faire diff text pour les langues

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

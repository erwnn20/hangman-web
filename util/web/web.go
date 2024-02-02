package hangmanWeb

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
)

var data Web

func Play() {
	data.initWeb(&data)

	// with js
	//http.HandleFunc("/connws/", connWs)
	//http.HandleFunc("/", render)

	http.HandleFunc("/game-input/", server)
	http.HandleFunc("/", game)

	rootDir, _ := os.Getwd()
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(rootDir+"/util/assets"))))
	http.Handle("/resources/", http.StripPrefix("/resources/", http.FileServer(http.Dir(rootDir+"/util/img"))))

	err := http.ListenAndServe("localhost:8080", nil)
	if err != nil {
		fmt.Println(err)
		return
	}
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

func renderTemplate(writer http.ResponseWriter, file string, datas interface{}) {
	rootDir, _ := os.Getwd()
	tmpl, err := template.ParseGlob(rootDir + "/util/templates/*html")
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}
	_ = tmpl.ExecuteTemplate(writer, file, datas)
}

func server(w http.ResponseWriter, r *http.Request) {
	data.Input = r.FormValue("text")
	//fmt.Printf("choice : %s\n", data.Input)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func game(w http.ResponseWriter, r *http.Request) {
	data.game.Message = ""

	data.makeChoice(&data)
	data.updateGame(&data)

	if data.game.Status != 0 {
		data.endGame(&data)
	}

	renderTemplate(w, "index", data)
}

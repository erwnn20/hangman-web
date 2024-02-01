package main

//CTRL+K+F
import (
	"fmt"
	"io/ioutil"
	"net/http"
)

type PageData struct {
	AlphabetLetters []string
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	// En-têtes pour indiquer que le contenu est HTML
	w.Header().Set("Content-Type", "text/html")

	// Lire le contenu du fichier HTML
	htmlContent, err := readFile("utils/index.html")
	if err != nil {
		handleHTMLError(w, err)
		return
	}

	// Écrire le contenu HTML dans la réponse
	fmt.Fprint(w, string(htmlContent))
}

func playHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")

	// Lire le contenu du fichier HTML pour la page
	htmlContent, err := readFile("utils/play.html")
	if err != nil {
		handleHTMLError(w, err)
		return
	}

	// Écrire le contenu HTML dans la réponse
	fmt.Fprint(w, string(htmlContent))
}

func gameHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")

	// Lire le contenu du fichier HTML pour la page 2
	htmlContent, err := readFile("utils/game.html")
	if err != nil {
		handleHTMLError(w, err)
		return
	}

	// Écrire le contenu HTML dans la réponse
	fmt.Fprint(w, string(htmlContent))
}

func saveHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")

	// Lire le contenu du fichier HTML pour la page 2
	htmlContent, err := readFile("utils/save.html")
	if err != nil {
		handleHTMLError(w, err)
		return
	}

	// Écrire le contenu HTML dans la réponse
	fmt.Fprint(w, string(htmlContent))
}

func languageHandler(w http.ResponseWriter, r *http.Request) {
	// En-têtes pour indiquer que le contenu est HTML
	w.Header().Set("Content-Type", "text/html")

	// Lire le contenu du fichier HTML
	htmlContent, err := readFile("utils/language.html")
	if err != nil {
		handleHTMLError(w, err)
		return
	}

	// Écrire le contenu HTML dans la réponse
	fmt.Fprint(w, string(htmlContent))
}

func cssHandler(w http.ResponseWriter, r *http.Request) {
	// En-têtes pour indiquer que le contenu est CSS
	w.Header().Set("Content-Type", "text/css")

	// Lire le contenu du fichier CSS
	cssContent, err := readFile("/CSS/styles.css")
	if err != nil {
		http.Error(w, "Erreur de lecture du fichier CSS", http.StatusInternalServerError)
		return
	}

	// Écrire le contenu CSS dans la réponse
	fmt.Fprint(w, string(cssContent))
}

func readFile(filename string) ([]byte, error) {
	content, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return content, nil
}

func handleHTMLError(w http.ResponseWriter, err error) {
	if err != nil {
		http.Error(w, "Erreur de lecture du fichier HTML", http.StatusInternalServerError)
		return
	}
}

func main() {
	// Définir des routes pour le HTML, le CSS et le traitement du niveau
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/play", playHandler)
	http.HandleFunc("/game", gameHandler)
	http.HandleFunc("/save", saveHandler)
	http.HandleFunc("/language", languageHandler)
	http.HandleFunc("/CSS/styles.css", cssHandler)

	// Démarrer le serveur sur le port 8080
	fmt.Println("Serveur écoutant sur le port 8080...")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Erreur:", err)
	}
}

package languages

type Languages struct {
	Name       string
	ImgPath    string
	Diminutive string
	Words      map[string]string
}

var English = Languages{
	Name:       "English",
	ImgPath:    "/resources/flag-eng.png",
	Diminutive: "eng",
	Words: map[string]string{
		"playBtn":     "Play",
		"savePageBtn": "Saves",
		"langPageBtn": "Languages",
		"exitBtn":     "Exit",

		"diffPageTitle": "Difficulty",
		"diff0":         "Easy",
		"diff1":         "Mid",
		"diff2":         "Hard",

		"newGameBtn": "New Game",

		"attemptsTxt":  "remaining attempts",
		"saveNameTxt":  "Save Name",
		"backBtn":      "Back",
		"saveErrorTxt": "This save already exist !",
		"crushBtn":     "Crush",

		"choiceTxt": "Choice",
		"saveBtn":   "SAVE",

		"letterTriedTxt": "Letter tried",
		"wordsTriedTxt":  "Words tried",

		"savePageTitle": "Saves",
		"noSaveTxt":     "No save",

		"langPageTitle":  "Languages",
		"currentLangTxt": "current",

		"error": "Error",
	},
}

var French = Languages{
	Name:       "Français",
	ImgPath:    "/resources/flag-fra.png",
	Diminutive: "fra",
	Words: map[string]string{
		"playBtn":     "Jouer",
		"savePageBtn": "Sauvegardes",
		"langPageBtn": "Langues",
		"exitBtn":     "Retour",

		"diffPageTitle": "Difficultés",
		"diff0":         "Facile",
		"diff1":         "Normale",
		"diff2":         "Difficile",

		"newGameBtn": "Nouvelle partie",

		"attemptsTxt":  " tentatives restantes",
		"saveNameTxt":  "Nom de la Sauvegarde",
		"backBtn":      "Retour",
		"saveErrorTxt": "Cette sauvegarde existe déjà !",
		"crushBtn":     "Écraser",

		"choiceTxt": "Choix",
		"saveBtn":   "Sauvegarder",

		"letterTriedTxt": "Lettres essayées",
		"wordsTriedTxt":  "Mots essayées",

		"savePageTitle": "Sauvegardes",
		"noSaveTxt":     "Aucune sauvegarde",

		"langPageTitle":  "Langues",
		"currentLangTxt": "actuelle",

		"error": "Erreur",
	},
}

var Spanish = Languages{
	Name:       "Español",
	ImgPath:    "/resources/flag-esp.png",
	Diminutive: "esp",
	Words: map[string]string{
		"playBtn":     "Play",
		"savePageBtn": "Saves",
		"langPageBtn": "Languages",
		"exitBtn":     "Exit",

		"diffPageTitle": "Difficulty",
		"diff0":         "Easy",
		"diff1":         "Mid",
		"diff2":         "Hard",

		"newGameBtn": "New Game",

		"attemptsTxt":  " remaining attempts",
		"saveNameTxt":  "Save Name",
		"backBtn":      "Back",
		"saveErrorTxt": "This save already exist !",
		"crushBtn":     "Crush",

		"choiceTxt": "Choice",
		"saveBtn":   "Save",

		"letterTriedTxt": "Letter tried",
		"wordsTriedTxt":  "Words tried",

		"savePageTitle": "Saves",
		"noSaveTxt":     "No save",

		"langPageTitle":  "Language",
		"currentLangTxt": "current",

		"error": "Error",
	},
}

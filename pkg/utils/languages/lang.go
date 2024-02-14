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
		"btnExit": "Exit",

		"userPlaceholder":      "New User",
		"userTxtGamePlayed":    "Game Played",
		"userTxtTotStat":       "Total stats",
		"userTxtAvgAtt":        "Average attempts",
		"userBtnSelect":        "Select",
		"scoreboardTxtHeading": "Scoreboard",
		"scoreboardTxtWins":    "Wins",
		"scoreboardTxtWinRate": "Win rate",
		"userTxtNoUser":        "No user",

		"indexTxtWelcome":    "Welcome",
		"indexBtnPlay":       "Play",
		"indexBtnSaves":      "Saves",
		"indexBtnLanguages":  "Languages",
		"indexBtnScoreboard": "Scoreboard",
		"indexBtnChangeUser": "Change user",

		"diffBtnEasy":   "Easy",
		"diffBtnNormal": "Normal",
		"diffBtnHard":   "Hard",

		"gameTxtRemainingAttempts": "Remaining Attempts",
		"gamePlaceholderSave":      "Save Name",
		"gameBtnBack":              "Back",
		"gameTxtSaveError":         "This save already exist !",
		"gameTxtSaveCrush":         "Crush",
		"gamePlaceholderInput":     "Enter the word",
		"gameBtnSend":              "Send",
		"gameBtnSave":              "Save",
		"gameTxtTriedLetters":      "Letters tried",
		"gameTxtTriedWords":        "Words tried",

		"victoryTxtHeading":  "VICTORY",
		"victoryTxtWord":     "You find the word",
		"victoryTxtIn":       "In",
		"victoryTxtAttempts": "Attempts",
		"defeatTxtHeading":   "DEFEAT",
		"defeatTxtWord":      "The word was",
		"endgameTxtHeading":  "Game Ended",

		"saveBtnLoad":   "Load",
		"saveBtnDel":    "Delete",
		"saveTxtNoSave": "No save",

		"langTxtHeading": "Choose your language",
		"langTxtCurrent": "Current language",

		"hangTxtIncorrectInput": "Incorrect input",
		"hangTxtAlreadyReveal":  "has already been revealed",
		"hangTxtAlreadyTried":   "has already been tried",
		"hangTxtPresent":        "is present",
		"hangTxtTime":           "times in the word",
		"hangTxtNotPresent":     "is not present in the word",
		"hangTxtNotWord":        "is not the word",
		"hangCommandTest":       "Test command",
		"hangCommandUnknown":    "Unknown command",
		"hangSaveIncorrect":     "Incorrect save name",
		"hangEndSaved":          "Game saved",
		"hangEndErrorWord":      "Error word to find",
		"hangEndErrorStatus":    "Game status error",
	},
}

var French = Languages{
	Name:       "Français",
	ImgPath:    "/resources/flag-fra.png",
	Diminutive: "fra",
	Words: map[string]string{
		"btnExit": "Menu",

		"userPlaceholder":      "Nouvel Utilisateur",
		"userTxtGamePlayed":    "Parties jouées",
		"userTxtTotStat":       "Stats totales",
		"userTxtAvgAtt":        "Tentatives moyennes",
		"userBtnSelect":        "Choisir",
		"scoreboardTxtHeading": "Classement",
		"scoreboardTxtWins":    "Victoire",
		"scoreboardTxtWinRate": "Ratio de Victoire",
		"userTxtNoUser":        "Aucun utilisateur",

		"indexTxtWelcome":    "Bienvenue",
		"indexBtnPlay":       "Jouer",
		"indexBtnSaves":      "Sauvegardes",
		"indexBtnLanguages":  "Langues",
		"indexBtnScoreboard": "Tableau des scores",
		"indexBtnChangeUser": "Changer d'utilisateur",

		"diffBtnEasy":   "Facile",
		"diffBtnNormal": "Normal",
		"diffBtnHard":   "Difficile",

		"gameTxtRemainingAttempts": "Tentatives restantes",
		"gamePlaceholderSave":      "Nom de la sauvegarde",
		"gameBtnBack":              "Retour",
		"gameTxtSaveError":         "Cette sauvegarde existe !",
		"gameTxtSaveCrush":         "Écraser",
		"gamePlaceholderInput":     "Entrer le mot",
		"gameBtnSend":              "Envoyer",
		"gameBtnSave":              "Sauvegarder",
		"gameTxtTriedLetters":      "Letters essayées",
		"gameTxtTriedWords":        "Mots essayés",

		"victoryTxtHeading":  "VICTOIRE",
		"victoryTxtWord":     "Vous avez trouvé le mot",
		"victoryTxtIn":       "En",
		"victoryTxtAttempts": "Tentatives",
		"defeatTxtHeading":   "DEFAITE",
		"defeatTxtWord":      "Le mot était",
		"endgameTxtHeading":  "Partie arrêtée",

		"saveBtnLoad":   "Charger",
		"saveBtnDel":    "Supprimer",
		"saveTxtNoSave": "Aucune Sauvegarde",

		"langTxtHeading": "Choisissez votre langue",
		"langTxtCurrent": "Langue actuelle",

		"hangTxtIncorrectInput": "Entrée incorrecte",
		"hangTxtAlreadyReveal":  "a déjà été révélée",
		"hangTxtAlreadyTried":   "a déjà été testée",
		"hangTxtPresent":        "est présente",
		"hangTxtTime":           "fois dans le mot",
		"hangTxtNotPresent":     "n'est pas présent dans le mot",
		"hangTxtNotWord":        "n'est pas le mot",
		"hangCommandTest":       "Commande de Test",
		"hangCommandUnknown":    "Commande inconnue",
		"hangSaveIncorrect":     "Nom de sauvegarde incorrecte",
		"hangEndSaved":          "Partie sauvegardée",
		"hangEndErrorWord":      "Erreur sur le mot à trouver",
		"hangEndErrorStatus":    "Erreur sur le status de la partie",
	},
}

var Spanish = Languages{
	Name:       "Español",
	ImgPath:    "/resources/flag-esp.png",
	Diminutive: "esp",
	Words: map[string]string{
		"btnExit": "Salir",

		"userPlaceholder":      "Nuevo Usuario",
		"userTxtGamePlayed":    "Partidas Jugadas",
		"userTxtTotStat":       "Estadísticas Totales",
		"userTxtAvgAtt":        "Intentos Promedio",
		"userBtnSelect":        "Seleccionar",
		"scoreboardTxtHeading": "Tabla de Posiciones",
		"scoreboardTxtWins":    "Victorias",
		"scoreboardTxtWinRate": "Tasa de Victoria",
		"userTxtNoUser":        "Sin Usuario",

		"indexTxtWelcome":    "Bienvenido",
		"indexBtnPlay":       "Jugar",
		"indexBtnSaves":      "Guardados",
		"indexBtnLanguages":  "Idiomas",
		"indexBtnScoreboard": "Tabla de Posiciones",
		"indexBtnChangeUser": "Cambiar Usuario",

		"diffBtnEasy":   "Fácil",
		"diffBtnNormal": "Normal",
		"diffBtnHard":   "Difícil",

		"gameTxtRemainingAttempts": "Intentos Restantes",
		"gamePlaceholderSave":      "Nombre de Guardado",
		"gameBtnBack":              "Atrás",
		"gameTxtSaveError":         "¡Este guardado ya existe!",
		"gameTxtSaveCrush":         "Aplastar",
		"gamePlaceholderInput":     "Ingresa la palabra",
		"gameBtnSend":              "Enviar",
		"gameBtnSave":              "Guardar",
		"gameTxtTriedLetters":      "Letras Intentadas",
		"gameTxtTriedWords":        "Palabras Intentadas",

		"victoryTxtHeading":  "VICTORIA",
		"victoryTxtWord":     "Encontraste la palabra",
		"victoryTxtIn":       "En",
		"victoryTxtAttempts": "Intentos",
		"defeatTxtHeading":   "DERROTA",
		"defeatTxtWord":      "La palabra era",
		"endgameTxtHeading":  "Juego Terminado",

		"saveBtnLoad":   "Cargar",
		"saveBtnDel":    "Eliminar",
		"saveTxtNoSave": "Sin Guardado",

		"langTxtHeading": "Elige tu Idioma",
		"langTxtCurrent": "Idioma Actual",

		"hangTxtIncorrectInput": "Entrada Incorrecta",
		"hangTxtAlreadyReveal":  "ya ha sido revelada",
		"hangTxtAlreadyTried":   "ya ha sido intentada",
		"hangTxtPresent":        "está presente",
		"hangTxtTime":           "veces en la palabra",
		"hangTxtNotPresent":     "no está presente en la palabra",
		"hangTxtNotWord":        "no es la palabra",
		"hangCommandTest":       "Comando de Prueba",
		"hangCommandUnknown":    "Comando Desconocido",
		"hangSaveIncorrect":     "Nombre de Guardado Incorrecto",
		"hangEndSaved":          "Juego guardado",
		"hangEndErrorWord":      "Palabra incorrecta para encontrar",
		"hangEndErrorStatus":    "Error en el estado del juego",
	},
}

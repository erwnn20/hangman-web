package languages

type Languages struct {
	Name       string
	Diminutive string
	ImgPath    string
}

var English = Languages{
	Name:       "English",
	Diminutive: "eng",
	ImgPath:    "/resources/flag-eng.png",
}

var French = Languages{
	Name:       "Français",
	Diminutive: "fra",
	ImgPath:    "/resources/flag-fra.png",
}

var Spanish = Languages{
	Name:       "Español",
	Diminutive: "esp",
	ImgPath:    "/resources/flag-esp.png",
}

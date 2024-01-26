package hangman

import (
	"slices"
	"strconv"
	"strings"
)

func listAddS(list *[]string, object string) {
	if !slices.Contains(*list, object) {
		*list = append(*list, object)
	}
}
func listAddB(list *[]byte, object byte) {
	*list = append(*list, object)
}

func checkInput(input string) string {
	if len(input) > 0 {
		if input[0] != '-' {
			for _, l := range input {
				if !((65 <= l && l <= 90) || (97 <= l && l <= 122)) {
					return ""
				}
			}
		}
	}
	return input
}

func suffixTxtFile(fileName string) string {
	if !strings.HasSuffix(fileName, ".txt") {
		fileName += ".txt"
	}
	return fileName
}

func toByteList(str string) []byte {
	var dataStr = strings.Split(str[1:len(str)-1], " ")
	var out []byte
	for _, b := range dataStr {
		add, _ := strconv.Atoi(b)
		listAddB(&out, byte(add))
	}
	return out
}

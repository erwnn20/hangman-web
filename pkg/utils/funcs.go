package utils

import (
	"math"
	"slices"
	"strings"
)

func ListAddS(list *[]string, object string) {
	if !slices.Contains(*list, object) {
		*list = append(*list, object)
	}
}

func CheckInput(input string) string {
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

func SuffixJsonFile(fileName string) string {
	if !strings.HasSuffix(fileName, ".json") {
		fileName += ".json"
	}
	return fileName
}

func SliceBoolCount(slice []bool, element bool) int {
	var count = 0
	for _, e := range slice {
		if e == element {
			count++
		}
	}
	return count
}

func round(num float64) int {
	return int(num + math.Copysign(0.5, num))
}

func ToFixed(num float64, precision int) float64 {
	output := math.Pow(10, float64(precision))
	return float64(round(num*output)) / output
}

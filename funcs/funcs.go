package funcs

import (
	"slices"
	"strings"
)

func ClearWords(src string, words []string) string {
	var res []string
	for _, s := range strings.Split(src, " ") {
		if slices.Contains(words, strings.ToLower(s)) {
			res = append(res, "****")
		} else {
			res = append(res, s)
		}
	}
	return strings.Join(res, " ")
}

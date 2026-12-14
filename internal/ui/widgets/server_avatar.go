package widgets

import (
	"strings"
	"unicode"
)

// serverInitials picks up to two letters from a name: "Prod Web" is "PW".
func serverInitials(name string) string {
	var out []rune
	for _, w := range strings.FieldsFunc(name, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		out = append(out, unicode.ToUpper([]rune(w)[0]))
		if len(out) == 2 {
			break
		}
	}
	if len(out) == 0 {
		return "?"
	}
	if len(out) == 1 {
		if r := []rune(name); len(r) > 1 && unicode.IsLetter(r[1]) {
			out = append(out, unicode.ToLower(r[1]))
		}
	}
	return string(out)
}

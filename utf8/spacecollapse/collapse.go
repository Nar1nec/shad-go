//go:build !solution

package spacecollapse

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func CollapseSpaces(input string) string {

	var builder strings.Builder

	builder.Grow(len(input))

	var wasSpace bool
	for len(input) > 0 {
		r, size := utf8.DecodeRuneInString(input)
		if unicode.IsSpace(r) {
			if !wasSpace {
				wasSpace = true
				builder.WriteRune(' ')
			}
		} else {
			wasSpace = false
			builder.WriteRune(r)
		}

		input = input[size:]
	}

	return builder.String()
}

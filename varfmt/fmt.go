//go:build !solution

package varfmt

import (
	"fmt"
	"strconv"
	"strings"
)

func Sprintf(format string, args ...interface{}) string {
	var builder strings.Builder
	builder.Grow(len(format))

	var autoIndex int

	for idx := strings.Index(format, "{"); idx >= 0; idx = strings.Index(format, "{") {
		builder.WriteString(format[:idx])

		idx2 := strings.Index(format, "}")
		content := format[idx+1 : idx2]

		argIndex := autoIndex
		if content != "" {
			if n, err := strconv.Atoi(content); err == nil {
				argIndex = n
			}
		}

		builder.WriteString(fmt.Sprint(args[argIndex]))

		format = format[idx2+1:]
		autoIndex++
	}

	builder.WriteString(format)

	return builder.String()
}

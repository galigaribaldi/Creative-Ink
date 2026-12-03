package ci

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// splitArgs groups quoted parts of a ci argument. Inside a quoted part, two
// consecutive matching quotes produce one literal quote. Backslashes are always literal.
func splitArgs(line string) ([]string, error) {
	var args []string
	var arg strings.Builder
	var quote rune
	started := false

	for len(line) > 0 {
		char, size := utf8.DecodeRuneInString(line)
		part := line[:size]
		line = line[size:]

		switch {
		case quote != 0 && char == quote:
			if len(line) > 0 && line[0] == byte(quote) {
				arg.WriteString(part)
				line = line[1:]
			} else {
				quote = 0
			}
		case quote == 0 && (char == '\'' || char == '"'):
			quote = char
			started = true
		case quote == 0 && unicode.IsSpace(char):
			if started {
				args = append(args, arg.String())
				arg.Reset()
				started = false
			}
		default:
			arg.WriteString(part)
			started = true
		}
	}

	if quote != 0 {
		return nil, errors.New("comillas sin cerrar")
	}
	if started {
		args = append(args, arg.String())
	}
	return args, nil
}

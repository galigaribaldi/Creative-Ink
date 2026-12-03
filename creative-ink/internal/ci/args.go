package ci

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// splitArgs groups quoted parts of a ci argument and removes the quote delimiters.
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
			quote = 0
		case quote == 0 && (char == '\'' || char == '"'):
			quote = char
			started = true
		case quote == 0 && unicode.IsSpace(char):
			if started {
				args = append(args, arg.String())
				arg.Reset()
				started = false
			}
		case quote == '"' && char == '\\' && len(line) > 0 && (line[0] == '"' || line[0] == '\\'):
			arg.WriteByte(line[0])
			line = line[1:]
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

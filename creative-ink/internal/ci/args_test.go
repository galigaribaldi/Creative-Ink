package ci

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSplitArgs(t *testing.T) {
	cases := []struct {
		name string
		line string
		want []string
	}{
		{"unquoted", "ci config get compile.auto", []string{"ci", "config", "get", "compile.auto"}},
		{"double quotes", "ci \"Mi tesis\"", []string{"ci", "Mi tesis"}},
		{"single quotes", "ci 'Mi tesis'", []string{"ci", "Mi tesis"}},
		{"embedded quotes", "titulo=\"Mi tesis\"-final", []string{"titulo=Mi tesis-final"}},
		{"adjacent quotes", "\"Mi \"'tesis'", []string{"Mi tesis"}},
		{"empty arguments", "ci \"\" '' valor", []string{"ci", "", "", "valor"}},
		{"double quote escapes", "\"a\\\"b\\\\c\\qd\"", []string{"a\"b\\c\\qd"}},
		{"literal backslashes", "a\\ b 'c\\ d\\'", []string{"a\\", "b", "c\\ d\\"}},
		{"windows paths", "C:\\Users\\x \"C:\\Users\\Mi tesis\"", []string{"C:\\Users\\x", "C:\\Users\\Mi tesis"}},
		{"different quotes", "\"a'b\" 'c\"d'", []string{"a'b", "c\"d"}},
		{"whitespace", " \t ci \t config  get\tcompile.auto  ", []string{"ci", "config", "get", "compile.auto"}},
		{"unicode whitespace", "ci\u00a0help\nstatus", []string{"ci", "help", "status"}},
		{"quoted whitespace", "ci 'a\tb  c'", []string{"ci", "a\tb  c"}},
		{"whitespace only", " \t ", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := splitArgs(tc.line)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestSplitArgsRejectsUnclosedQuotes(t *testing.T) {
	for _, line := range []string{"ci \"abc", "ci 'abc", "ci \"abc\\\"", "ci \"abc\\"} {
		_, err := splitArgs(line)
		require.EqualError(t, err, "comillas sin cerrar", "%q", line)
	}
}

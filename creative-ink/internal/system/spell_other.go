//go:build !darwin

package system

import "context"

func SpellLanguages() []string { return nil }

func CheckWords(context.Context, string, []string) (map[string][]string, error) {
	return nil, ErrSpellUnavailable
}

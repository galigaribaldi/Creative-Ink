//go:build !darwin

package system

import (
	"context"
	"errors"
	"testing"
)

func TestUnavailableSpelling(t *testing.T) {
	if _, err := CheckWords(context.Background(), "", nil); !errors.Is(err, ErrSpellUnavailable) || SpellLanguages() != nil {
		t.Fatal(err)
	}
}

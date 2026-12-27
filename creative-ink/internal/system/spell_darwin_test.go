//go:build darwin

package system

import (
	"context"
	"errors"
	"testing"

	"creative-ink/internal/core"
)

func TestNativeSpelling(t *testing.T) {
	ctx := context.Background()
	if _, err := CheckWords(ctx, "xx", nil); !errors.Is(err, core.ErrSpellLanguage) {
		t.Fatal(err)
	}
	t.Logf("Idiomas disponibles: %v", SpellLanguages())
	bad, err := CheckWords(ctx, "es", []string{"casa", "kasa"})
	if errors.Is(err, core.ErrSpellLanguage) {
		t.Skip("El sistema no ofrece español")
	}
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := bad["casa"]; ok || len(bad["kasa"]) == 0 || len(bad["kasa"]) > 5 {
		t.Fatal(bad)
	}
}

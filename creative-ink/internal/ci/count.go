package ci

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"creative-ink/internal/core"
)

func runCount(ctx context.Context, args []string, env Env) (string, error) {
	if len(args) != 0 {
		return "", usage("ci count no lleva argumentos")
	}
	if env.Target == "" {
		return "No hay documento: abre un .tex o marca el archivo principal (★).\n", nil
	}
	folder := env.Location.Folder
	if folder == "" {
		folder = filepath.Dir(env.Target)
	}
	count, err := core.CountWords(ctx, folder, env.Target)
	if err != nil {
		return "", err
	}
	out := fmt.Sprintf("%s palabras en %s archivos (sin preámbulo, comandos, comentarios ni matemáticas)\n", groupedNumber(count.Words), groupedNumber(count.Files))
	if count.Truncated {
		out += "⚠ recuento incompleto\n"
	}
	return out, nil
}

func groupedNumber(n int) string {
	s := strconv.Itoa(n)
	var parts []string
	for len(s) > 3 {
		parts = append(parts, s[len(s)-3:])
		s = s[:len(s)-3]
	}
	parts = append(parts, s)
	for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
		parts[i], parts[j] = parts[j], parts[i]
	}
	return strings.Join(parts, " ")
}

package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	"creative-ink/internal/core"
)

func (a *App) GetWordCount() (core.WordCount, error) {
	ctx, cancel := context.WithCancel(context.Background())
	a.wordCountMu.Lock()
	if a.wordCountCancel != nil {
		a.wordCountCancel()
	}
	a.wordCountCancel = cancel
	a.wordCountMu.Unlock()
	defer cancel()
	folder, _ := a.workspace()
	root := a.compileTarget()
	if folder == "" || !strings.EqualFold(filepath.Ext(root), ".tex") {
		root = ""
	}
	result, err := core.CountWords(ctx, folder, root)
	if errors.Is(err, context.Canceled) {
		return core.WordCount{}, nil
	}
	return result, err
}

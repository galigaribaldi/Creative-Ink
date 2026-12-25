package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	"creative-ink/internal/core"
)

func (a *App) GetOutline() (core.Outline, error) {
	ctx, cancel := context.WithCancel(context.Background())
	a.outlineMu.Lock()
	if a.outlineCancel != nil {
		a.outlineCancel()
	}
	a.outlineCancel = cancel
	a.outlineMu.Unlock()
	defer cancel()
	folder, _ := a.workspace()
	root := a.compileTarget()
	if folder == "" || !strings.EqualFold(filepath.Ext(root), ".tex") {
		root = ""
	}
	result, err := core.BuildOutline(ctx, folder, root)
	if errors.Is(err, context.Canceled) {
		return core.BuildOutline(context.Background(), "", "")
	}
	return result, err
}

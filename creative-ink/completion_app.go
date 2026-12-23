package main

import (
	"context"
	"errors"

	"creative-ink/internal/core"
)

// GetCompletionIndex returns project definitions, canceling any older scan.
func (a *App) GetCompletionIndex() (core.CompletionIndex, error) {
	ctx, cancel := context.WithCancel(context.Background())
	a.completionMu.Lock()
	if a.completionCancel != nil {
		a.completionCancel()
	}
	a.completionCancel = cancel
	a.completionMu.Unlock()
	defer cancel()
	folder, _ := a.workspace()
	result, err := core.BuildCompletionIndex(ctx, folder, a.openSingleFile())
	if errors.Is(err, context.Canceled) {
		return core.BuildCompletionIndex(context.Background(), "", "")
	}
	return result, err
}

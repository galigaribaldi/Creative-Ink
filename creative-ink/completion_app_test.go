package main

import "testing"

func TestGetCompletionIndexWithoutFolder(t *testing.T) {
	a := &App{}
	r, err := a.GetCompletionIndex()
	if err != nil || r.Labels == nil || r.Citations == nil || r.Commands == nil || r.Environments == nil {
		t.Fatalf("empty index: %+v, %v", r, err)
	}
}

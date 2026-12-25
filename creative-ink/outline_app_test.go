package main

import "testing"

func TestGetOutlineWithoutFolder(t *testing.T) {
	r, err := (&App{}).GetOutline()
	if err != nil || r.Root != "" || r.Items == nil || len(r.Items) != 0 || r.Missing == nil || len(r.Missing) != 0 {
		t.Fatalf("empty outline: %+v, %v", r, err)
	}
}

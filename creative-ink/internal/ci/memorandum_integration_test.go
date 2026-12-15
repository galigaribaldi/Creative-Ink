//go:build memorandum

package ci

import (
	"reflect"
	"strings"
	"testing"

	"github.com/galigaribaldi/Memorandum-tex/tools/pkg/params"
)

func TestTemplateNewArgumentsReachMemorandumParams(t *testing.T) {
	line := `templates new prueba "Mi tesis" DIR="C:\Mi carpeta\" titulo="Tesis de Ana" color=Teal`
	args, err := splitArgs(line)
	if err != nil {
		t.Fatal(err)
	}
	wantArgs := []string{"templates", "new", "prueba", "Mi tesis", `DIR=C:\Mi carpeta\`, "titulo=Tesis de Ana", "color=Teal"}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("splitArgs() = %#v, want %#v", args, wantArgs)
	}

	var assignments []string
	var destination string
	for _, word := range args[4:] {
		if strings.HasPrefix(word, "DIR=") {
			destination = strings.TrimPrefix(word, "DIR=")
			continue
		}
		assignments = append(assignments, word)
	}
	if destination != `C:\Mi carpeta\` {
		t.Fatalf("DIR = %q, want %q", destination, `C:\Mi carpeta\`)
	}

	got, err := params.ParseAssignments(assignments)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"titulo": "Tesis de Ana", "color": "Teal"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseAssignments() = %#v, want %#v", got, want)
	}
}

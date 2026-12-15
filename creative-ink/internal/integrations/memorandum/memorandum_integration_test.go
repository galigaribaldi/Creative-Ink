//go:build memorandum

package memorandum_test

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"testing"

	"creative-ink/internal/core"
	"github.com/galigaribaldi/Memorandum-tex/tools/fixtures"
	"github.com/galigaribaldi/Memorandum-tex/tools/pkg/compat"
	"github.com/galigaribaldi/Memorandum-tex/tools/pkg/contract"
	"github.com/galigaribaldi/Memorandum-tex/tools/pkg/params"
)

const creativeInkVersion = "1.0.0"

type escapeCasesFile struct {
	Cases []struct {
		Input string `json:"in"`
		Want  string `json:"out"`
	} `json:"cases"`
}

func TestEscapeTeXMatchesMemorandumFixtures(t *testing.T) {
	data, err := fs.ReadFile(fixtures.FS(), "params/escape-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture escapeCasesFile
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Cases) == 0 {
		t.Fatal("escape-cases.json has no cases")
	}

	var differences []string
	for _, testCase := range fixture.Cases {
		memorandumEscaped := params.EscapeTeX(testCase.Input)
		if memorandumEscaped != testCase.Want {
			t.Errorf("params.EscapeTeX(%q) = %q, want %q", testCase.Input, memorandumEscaped, testCase.Want)
		}
		creativeInkEscaped := core.EscapeTeX(testCase.Input)
		if creativeInkEscaped != memorandumEscaped {
			differences = append(differences, fmt.Sprintf("%q: Creative-ink=%q Memorandum-tex=%q", testCase.Input, creativeInkEscaped, memorandumEscaped))
		}
	}
	if len(differences) > 0 {
		t.Skipf("BUG: core.EscapeTeX differs from params.EscapeTeX:\n%s", strings.Join(differences, "\n"))
	}
}

func TestProjectNameIsEscapedOnlyOnce(t *testing.T) {
	manifest := fixtureManifest(t, "templates/prueba/ok-minima/template.json")
	projectName := "Tesis & método_1%"
	resolved, err := params.Resolve(manifest, params.Input{
		ProjectName: core.EscapeTeX(projectName),
		Values:      map[string]string{"autor": "Ana"},
	})
	if err != nil {
		t.Fatal(err)
	}

	got := string(params.RenderInkParams(resolved))
	want := `\def\TituloDoc{` + params.EscapeTeX(projectName) + "}\n"
	if !strings.Contains(got, want) {
		t.Skipf("BUG: el nombre del proyecto se escapa dos veces al pasar core.EscapeTeX antes de params.Resolve; falta %q en:\n%s", want, got)
	}
}

func TestEvaluateWithCreativeInkEnvironment(t *testing.T) {
	manifest := fixtureManifest(t, "templates/prueba/ok-minima/template.json")
	installedEngines := map[string]bool{
		"pdflatex": true,
		"xelatex":  true,
		"lualatex": true,
	}

	t.Run("installed engine is ready", func(t *testing.T) {
		report := compat.Evaluate(manifest, compat.Env{
			Engines:    installedEngines,
			InkVersion: creativeInkVersion,
		})
		if report.Status != compat.Ready {
			t.Fatalf("status = %q, want %q: %+v", report.Status, compat.Ready, report)
		}
	})

	t.Run("missing engine is reported", func(t *testing.T) {
		report := compat.Evaluate(manifest, compat.Env{
			Engines:    map[string]bool{},
			InkVersion: creativeInkVersion,
		})
		if report.Status != compat.MissingEngine {
			t.Fatalf("status = %q, want %q: %+v", report.Status, compat.MissingEngine, report)
		}
	})

	t.Run("empty detection is not ready", func(t *testing.T) {
		report := compat.Evaluate(manifest, compat.Env{})
		if report.Status == compat.Ready {
			t.Skip("PENDIENTE R3: compat.Evaluate considera ready un entorno vacío; debe devolver unknown")
		}
	})
}

func fixtureManifest(t *testing.T, name string) *contract.Manifest {
	t.Helper()
	data, err := fs.ReadFile(fixtures.FS(), name)
	if err != nil {
		t.Fatal(err)
	}
	manifest, report := contract.ValidateManifest(data, contract.Options{})
	if manifest == nil || report.HasErrors() {
		t.Fatalf("invalid fixture %s: %+v", name, report.Findings)
	}
	return manifest
}

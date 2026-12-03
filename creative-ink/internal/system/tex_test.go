package system

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"
)

func TestInstalledEngines(t *testing.T) {
	for _, tc := range []struct {
		name      string
		installed map[string]bool
		want      []string
	}{
		{"none", map[string]bool{"latexmk": true}, []string{}},
		{"subset", map[string]bool{"lualatex": true, "pdflatex": true, "bibtex": true}, []string{"pdflatex", "lualatex"}},
		{"all", map[string]bool{"lualatex": true, "xelatex": true, "pdflatex": true}, []string{"pdflatex", "xelatex", "lualatex"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := installedEngines(func(name string) bool { return tc.installed[name] })
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("installedEngines() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestHasFilesResults(t *testing.T) {
	tool := filepath.Join(t.TempDir(), "kpsewhich")
	fontspec := filepath.Join("tex tree", "fontspec.sty")
	beamer := filepath.Join("tex tree", "beamer.cls")
	for _, tc := range []struct {
		name        string
		names       []string
		output      string
		exitCode    int
		want        map[string]bool
		wantExitErr bool
	}{
		{"paths out of order", []string{"fontspec.sty", "beamer.cls"}, beamer + "\r\n" + fontspec + "\n", 0, map[string]bool{"fontspec.sty": true, "beamer.cls": true}, false},
		{"exit 1 with matches", []string{"fontspec.sty", "beamer.cls", "fontspec.sty"}, beamer + "\nother.sty\n", 1, map[string]bool{"fontspec.sty": false, "beamer.cls": true}, false},
		{"exit 1 without matches", []string{"fontspec.sty"}, "", 1, map[string]bool{"fontspec.sty": false}, false},
		{"exit 2 with two missing", []string{"fontspec.sty", "beamer.cls", "geometry.sty"}, beamer + "\n", 2, map[string]bool{"fontspec.sty": false, "beamer.cls": true, "geometry.sty": false}, false},
		{"empty lines are ignored", []string{"."}, "\r\n", 0, map[string]bool{".": false}, false},
		{"unexpected exit code", []string{"fontspec.sty"}, fontspec + "\n", 2, nil, true},
		{"64 names", slices.Repeat([]string{"fontspec.sty"}, 64), fontspec, 0, map[string]bool{"fontspec.sty": true}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lookups, runs := 0, 0
			got, err := hasFiles(context.Background(), tc.names, func(name string) (string, bool) {
				lookups++
				if name != "kpsewhich" {
					t.Fatalf("lookup(%q), want kpsewhich", name)
				}
				return tool, true
			}, func(ctx context.Context, bin string, args ...string) ([]byte, error) {
				runs++
				wantArgs := append([]string{"--"}, tc.names...)
				if bin != tool || !reflect.DeepEqual(args, wantArgs) {
					t.Fatalf("command = %q %q, want %q %q", bin, args, tool, wantArgs)
				}
				if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) > 5*time.Second {
					t.Fatalf("command deadline = %v, want at most five seconds", deadline)
				}
				if tc.exitCode == 0 {
					return []byte(tc.output), nil
				}
				return []byte(tc.output), kpsewhichTestExitError(t, tc.exitCode)
			})
			if lookups != 1 || runs != 1 {
				t.Fatalf("lookups = %d, runs = %d, want one of each", lookups, runs)
			}
			if tc.wantExitErr {
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) || exitErr.ExitCode() != tc.exitCode {
					t.Fatalf("error = %v, want wrapped exit code %d", err, tc.exitCode)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("HasFiles() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestHasFilesRejectsInvalidNames(t *testing.T) {
	for _, tc := range []struct {
		name  string
		names []string
	}{
		{"empty name", []string{""}},
		{"forward slash", []string{"dir/fontspec.sty"}},
		{"backslash", []string{`dir\fontspec.sty`}},
		{"leading dash", []string{"--help"}},
		{"65 names", slices.Repeat([]string{"fontspec.sty"}, 65)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := hasFiles(context.Background(), tc.names, nil, nil)
			if err == nil || got != nil {
				t.Errorf("HasFiles() = %v, %v, want only a validation error", got, err)
			}
		})
	}
}

func TestHasFilesWithoutRunningCommand(t *testing.T) {
	t.Run("no names", func(t *testing.T) {
		got, err := HasFiles(context.Background(), nil)
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("HasFiles() = %v, %v, want an empty map", got, err)
		}
	})
	t.Run("missing kpsewhich", func(t *testing.T) {
		got, err := hasFiles(context.Background(), []string{"fontspec.sty"}, func(string) (string, bool) {
			return "", false
		}, nil)
		if got != nil || !errors.Is(err, ErrNoKpsewhich) {
			t.Errorf("HasFiles() = %v, %v, want ErrNoKpsewhich", got, err)
		}
	})
	t.Run("already canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		got, err := hasFiles(ctx, []string{"fontspec.sty"}, nil, nil)
		if got != nil || !errors.Is(err, context.Canceled) || err == context.Canceled {
			t.Errorf("HasFiles() = %v, %v, want wrapped context.Canceled", got, err)
		}
	})
}

func TestHasFilesDiscardsOutputOnContextError(t *testing.T) {
	for _, tc := range []struct {
		name string
		want error
	}{
		{"canceled", context.Canceled},
		{"deadline", context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
			defer cancel()
			got, err := hasFiles(ctx, []string{"fontspec.sty"}, func(string) (string, bool) {
				return "kpsewhich", true
			}, func(probeCtx context.Context, _ string, _ ...string) ([]byte, error) {
				if tc.want == context.Canceled {
					cancel()
				}
				<-probeCtx.Done()
				return []byte("fontspec.sty\n"), nil
			})
			if got != nil || !errors.Is(err, tc.want) || err == tc.want {
				t.Errorf("HasFiles() = %v, %v, want wrapped %v", got, err, tc.want)
			}
		})
	}
}

func kpsewhichTestExitError(t *testing.T, code int) error {
	t.Helper()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("CREATIVE_INK_TEST_KPSEWHICH_PATH", ToolPATH())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := runKpsewhich(ctx, bin, "-test.run=^TestKpsewhichProcess$", "--", strconv.Itoa(code))
	var exitErr *exec.ExitError
	if string(out) != "fontspec.sty\n" || !errors.As(err, &exitErr) || exitErr.ExitCode() != code {
		t.Fatalf("test process = %q, %v, want file path and exit code %d", out, err, code)
	}
	return err
}

func TestKpsewhichProcess(t *testing.T) {
	wantPATH, ok := os.LookupEnv("CREATIVE_INK_TEST_KPSEWHICH_PATH")
	if !ok || len(os.Args) != 4 || os.Args[2] != "--" {
		return
	}
	if got := os.Getenv("PATH"); got != wantPATH {
		t.Fatalf("PATH = %q, want %q", got, wantPATH)
	}
	code, err := strconv.Atoi(os.Args[3])
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println("fontspec.sty")
	os.Exit(code)
}

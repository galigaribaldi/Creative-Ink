package core

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// A settings.json left empty or cut by a crash must not block every later
// save (trust, recents, config): it is set aside as .bad and rebuilt.
func TestUpdateSettingsRecoversFromCorruptFile(t *testing.T) {
	for _, content := range []string{"", `{"repositoryPath": "/a`} {
		path := filepath.Join(t.TempDir(), "settings.json")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		s, err := UpdateSettings(path, func(s *Settings) { s.RepositoryPath = "/r" })
		if err != nil || s.RepositoryPath != "/r" {
			t.Fatalf("%q: got %+v, %v", content, s, err)
		}
		if got, _ := os.ReadFile(path + ".bad"); string(got) != content {
			t.Fatalf("%q: .bad = %q", content, got)
		}
	}
}

func TestSaveDocumentKeepsMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "build.sh")
	if err := os.WriteFile(path, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := NewFileManager().SaveDocument("new", path); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(path); runtime.GOOS != "windows" && info.Mode().Perm() != 0o755 {
		t.Fatalf("mode = %v", info.Mode().Perm())
	}
}

package core

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClaudeProjectSlug(t *testing.T) {
	assert.Equal(t, "-Users-ana-Documents-Personal-Documents-Mi-Tesis-2",
		ClaudeProjectSlug("/Users/ana/Documents/Personal_Documents/Mi Tesis.2"))
	assert.Equal(t, "C--Users-ana-Tesis", ClaudeProjectSlug(`C:\Users\ana\Tesis`))
}

func TestAgentMemoriesAreFoundAndMerged(t *testing.T) {
	home := t.TempDir()
	src := filepath.Join(t.TempDir(), "Tesis")
	dst := filepath.Join(t.TempDir(), "Tesis-copia")
	require.NoError(t, os.MkdirAll(src, 0o755))
	assert.Empty(t, FindAgentMemories(home, src))
	assert.Empty(t, CopyAgentMemories(home, src, dst))

	mem := filepath.Join(home, ".claude", "projects", ClaudeProjectSlug(src), "memory")
	writeTree(t, mem, map[string]string{
		"MEMORY.md":      "- [Plan](plan.md)\n",
		"plan.md":        "El proyecto vive en " + src + "\n",
		"notas/extra.md": "x",
	})
	found := FindAgentMemories(home, src)
	require.Len(t, found, 1)
	assert.Equal(t, "Claude Code", found[0].Agent)
	assert.Equal(t, 3, found[0].Files)

	target := filepath.Join(home, ".claude", "projects", ClaudeProjectSlug(dst), "memory")
	writeTree(t, target, map[string]string{"MEMORY.md": "propia\n"})
	warnings := CopyAgentMemories(home, src, dst)
	require.Len(t, warnings, 2)
	assert.Contains(t, warnings[0], "2 archivos")
	assert.Contains(t, warnings[0], "1 ya existían")
	assert.Contains(t, warnings[1], "ruta original")

	data, err := os.ReadFile(filepath.Join(target, "MEMORY.md"))
	require.NoError(t, err)
	assert.Equal(t, "propia\n", string(data), "never replaces a note")
	info, err := os.Stat(filepath.Join(target, "notas", "extra.md"))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

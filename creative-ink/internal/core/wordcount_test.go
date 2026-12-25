package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCountWords(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "main.tex")
	content := `preamble words
\begin{document}
\textbf{dos palabras} acción niño bien-estar % ignored words
\cite{a,b} $math words$ \(more math\) \[display math\]
\begin{align*} x + text \end{align*}
\input{child}
\end{document} ignored`
	if err := os.WriteFile(root, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "child.tex"), []byte("otras palabras"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := CountWords(context.Background(), dir, root)
	if err != nil {
		t.Fatal(err)
	}
	if got.Words != 7 || got.Files != 2 || got.Root != root || got.Truncated {
		t.Fatalf("unexpected count: %+v", got)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := CountWords(ctx, dir, root); err != context.Canceled {
		t.Fatalf("cancellation: %v", err)
	}
}

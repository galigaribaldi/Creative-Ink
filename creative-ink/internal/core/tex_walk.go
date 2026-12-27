package core

import (
	"bytes"
	"context"
	"io"
	"os"
	"unicode/utf8"
)

// walkTeXFiles lets each scanner decide which includes are active in its syntax.
func walkTeXFiles(ctx context.Context, folder, root, first string, skip func(string) bool, scan func(path, source string, include func(string)) error) (truncated bool, err error) {
	visited := map[string]bool{}
	var visit func(string, int) error
	visit = func(path string, depth int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if (skip != nil && skip(path)) || visited[path] {
			return nil
		}
		if depth > 16 || len(visited) >= 2000 {
			truncated = true
			return nil
		}
		visited[path] = true
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() > MaxEditableBytes {
			truncated = true
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		data, err := io.ReadAll(io.LimitReader(f, MaxEditableBytes+1))
		f.Close()
		if err != nil {
			return err
		}
		if len(data) > MaxEditableBytes || !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			truncated = true
			return nil
		}
		return scan(path, string(data), func(arg string) {
			if child := resolveOutlineInclude(folder, root, path, arg); child != "" {
				_ = visit(child, depth+1)
			}
		})
	}
	err = visit(first, 0)
	if err == nil {
		err = ctx.Err()
	}
	return
}

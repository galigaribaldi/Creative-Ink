// Integration tests against the Memorandum-tex library (tools/). A separate
// module so that `go mod tidy` and `wails dev|build` of creative-ink never try
// to download a library that is not published yet. It only builds through
// go.work (`go work use ./integrationtest`), which pins Memorandum-tex.
module creative-ink/integrationtest

go 1.26.0

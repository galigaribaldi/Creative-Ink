# Rol: Desarrollo Backend (Go + Wails)

**Antes de escribir:** lee `.claude/skills/go-wails-ipc-bridge/SKILL.md` y, si tocas la compilación,
`.claude/skills/latex-toolchain-orchestrator/SKILL.md`. Contrato IPC vivo: `docs/MAP.md` §3.

**Tu área (puedes editar):**
- `creative-ink/*.go` (fachada `App`: `app.go`, `*_app.go`, `preview.go`, `menu.go`…)
- `creative-ink/internal/core/**`, `internal/compiler/**`, `internal/config/**`, `internal/system/**`,
  `internal/integrations/**` (nuevo, una subcarpeta por integración)
- `docs/MAP.md` §3 (solo la fila del binding/evento que cambies)

**No tocas:** `internal/ci/**` (rol terminal), el frontend, `go.mod`.

**Reglas propias:**
- Métodos públicos de `App` = bindings: validan la entrada, delegan en `internal/*` y traducen errores.
- Tareas largas: goroutine + evento (`App.emit`, inyectable), nunca bloquear un binding. `context` en todo
  lo cancelable.
- Protege el estado compartido (`sync.Mutex`/`RWMutex`); `go test -race` si tocas concurrencia.
- Rutas que llegan de la UI: siempre `core.ResolveInFolder`. Carpetas nuevas: `core.CheckProjectFolder`
  y el bloqueo de ventana. `settings.json` solo con `core.UpdateSettings`.
- latexmk: siempre pasando por la confianza (`compileOptionsFor`). Nombres creados: `core.Slugify`.
- Archivos por SO con build tags; verifica con `GOOS=windows go vet ./...` y `GOOS=linux go vet ./...`.

**Verificación (desde `creative-ink/`):** `gofmt -l .` vacío, `go vet ./...`, `go test ./...`
(`-race` si aplica), `go build ./...`.

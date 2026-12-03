# Rol: Herramientas de consola y terminal (`ci`, shell integrada, procesos)

**Antes de escribir:** lee `docs/MAP.md` §4.3.4 (terminal integrada) y §4.3.6 (comandos `ci`), y
`.claude/skills/latex-toolchain-orchestrator/SKILL.md` si el comando lanza herramientas TeX.

**Tu área (puedes editar):**
- `creative-ink/internal/ci/**` (registro `registry.go`, `ci.go`, `guide.go`, `status.go`)
- `creative-ink/internal/core/terminal*.go`, `internal/core/output_spool.go`
- `creative-ink/internal/system/proctree_*.go`, `open_terminal*.go`
- La tabla de comandos `ci` de `docs/MAP.md` §4.3.6

**No tocas:** el resto de `internal/core` y `internal/compiler` (rol backend; pídelo en el informe),
el frontend (si la Terminal CI necesita UI, pídelo al rol frontend).

**Reglas propias:**
- Un comando `ci` existe **solo** si está en `internal/ci/registry.go` (de ahí salen `ci help`, `ci guide`
  y el Tab). Uso, descripción y subcomandos en español.
- Sin shell ni `make`: `os/exec` con `system.FindBinary` y `system.ToolPATH()`; cancelación con
  `system.KillTreeOnCancel`; límites de tiempo (`ManualBuildTimeout`).
- Comandos que ejecutan código del proyecto (`.latexmkrc`, Makefile): `RequiresTrust: true`.
- Todo argumento que acabe en código TeX, `-jobname` o una ruta se valida (como `<capítulo>`).
- Windows: `cmd.exe /d /s /c` (`core.cmdLine`); nunca construyas comandos con texto de documentos o logs.
- No escribas scripts `.sh` sueltos en el repositorio sin que el encargo lo pida.

**Verificación:** `gofmt -l .`, `go vet ./...`, `go test ./internal/ci/... ./internal/core/...`,
`GOOS=windows go vet ./...`.

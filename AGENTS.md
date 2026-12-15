# AGENTS.md — Creative-ink (instrucciones para Codex)

Editor LaTeX de escritorio (Go + Wails v2, Svelte 5 + Vite). La **fuente de verdad** del proyecto es
`CLAUDE.md` (reglas y gotchas) y `docs/MAP.md` (arquitectura y contrato IPC, §3). Léelos antes de cambiar
nada en el área que te toque. Si algo de este archivo contradice a `CLAUDE.md`, manda `CLAUDE.md`.

## Cómo se trabaja aquí
- **Codex desarrolla; Claude y el programador auditan.** Tu trabajo termina con un diff sin commit y un
  informe. Nadie da por bueno un cambio hasta que lo revisan.
- Cada encargo llega como un archivo en `.codex/tasks/<id>.md` con un **rol** (`.codex/roles/<rol>.md`).
  Haz **solo** lo que pide el encargo y **solo** en los archivos de tu rol. Si necesitas tocar otro
  archivo, no lo hagas: anótalo en el informe como "Necesita a <rol>".
- Si el encargo es ambiguo o choca con una decisión pendiente de `CLAUDE.md` (modelo de plugins,
  TypeScript, licencia, patrón final de IPC, `--shell-escape`), **para y pregunta en el informe**.

## Prohibido (solo lo ejecuta el programador)
También lo bloquea `.codex/rules/default.rules`, pero respétalo aunque una regla falte:
- **Git que escribe:** `add`, `rm`, `commit`, `push`, `reset`, `restore`, `checkout`, `switch`,
  `branch`, `merge`, `rebase`, `stash`, `tag`, `clean`, `apply`, `worktree`. Lectura libre: `status`,
  `diff`, `log`, `show`.
- **Instalar o arrancar:** `npm`/`npx`/`pnpm`/`yarn`/`bun`, `go get|install|run|generate`,
  `go mod tidy|download|edit`, `go work`, `wails init|dev|build|generate`, `brew`, `apt`, `tlmgr`, `sudo`,
  `pip`, `curl`, `wget`, `gh`.
- **Compiladores LaTeX:** `latexmk`, `xelatex`, `pdflatex`, `lualatex`, `biber`, `bibtex`.
- **Borrar por shell** (`rm`, `rmdir`…). Si un archivo sobra, quítalo con un parche y dilo en el informe.
- **No edites** `frontend/wailsjs/` (lo genera Wails), `go.mod`/`go.sum`, `package.json`/`package-lock.json`,
  `.claude/`, `.codex/` ni `CLAUDE.md`. Si hace falta una dependencia nueva, pídela en el informe.
- **Otros repositorios:** nunca escribas en `../Memorandum-tex` ni en `../Memorandum-tex-pin` (el commit fijo que usa
  `go.work`). Si Creative-ink necesita algo de allí, dilo en el informe: Claude lo apunta en el buzón de
  `docs/MAP.md` §4.8 ("Buzón: solicitudes a Memorandum-tex"). Reglas completas: `CLAUDE.md`, "Trabajo entre
  repositorios y sprints".

## Permitido para verificar (desde `creative-ink/`)
`go build ./...`, `go vet ./...`, `go test ./...` (con `-race` si tocas concurrencia), `gofmt -l .`,
`GOOS=windows go vet ./...` y `GOOS=linux go vet ./...` si tocas archivos por SO,
y `node .claude/skills/ui-svelte-architect/scripts/check-svelte.mjs` (solo lectura) en el frontend.
No hay red en el sandbox: no intentes descargar módulos.

## Reglas de código
- Identificadores, código y comentarios técnicos en **inglés**; textos de la UI, mensajes al usuario y el
  informe en **español**.
- `app.go` (y `*_app.go`) es la **única** fachada IPC. `internal/*` nunca importa Wails; recibe callbacks.
- Nunca `sh -c` ni shell para procesos internos (única excepción: `RunTerminalCommand`). Procesos
  cancelables con `system.KillTreeOnCancel`; binarios con `system.FindBinary`.
- Svelte 5 con runes (`$state`, `$derived`, `$effect`, `onclick`). Nada de `{@html}` con contenido externo.
  Abrir archivos siempre con `openFile()` de `actions.js`.
- Comandos `ci` solo en `internal/ci/registry.go`. Configuración solo vía el servicio `internal/config`.
- Toda función nueva con tests (`*_test.go`, sin red, sin LaTeX real; usa las inyecciones existentes:
  `emit`, `pickFolder`, `watchFolder`…).
- Si añades o cambias un binding o un evento, actualiza la tabla de `docs/MAP.md` §3 en el mismo cambio.

## Informe final (obligatorio, tu último mensaje)
```
## Resultado: <hecho | parcial | bloqueado>
### Archivos cambiados
- ruta — qué y por qué (1 línea)
### Verificación
- comando → resultado (pega solo las líneas que importan)
### Riesgos y dudas para el auditor
- …
### Necesita a otro rol / al programador
- … (comandos que debe ejecutar el programador, p. ej. `wails dev` para regenerar bindings)
### Commit propuesto
<tipo>(<ámbito>): <mensaje en español>   ← sin Co-Authored-By ni atribuciones
```

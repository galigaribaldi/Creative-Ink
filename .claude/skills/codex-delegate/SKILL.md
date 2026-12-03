---
name: codex-delegate
description: Delegate Creative-ink implementation work to Codex agents (roles frontend, backend, terminal, qa-security) and audit their result. Use when the user asks to have Codex implement, develop or test something, to split a task among the four agent roles, or to review/audit what Codex produced. Claude plans and audits; Codex writes the code.
---

# Codex desarrolla, Claude audita

Objetivo: ahorrar tokens de Claude. Claude **no** lee archivos enteros ni escribe la implementación;
escribe encargos cortos, lanza Codex, y audita el **diff** y el **informe**.

## Piezas
- `AGENTS.md` — reglas que Codex carga solo (prohibiciones, verificación, formato del informe).
- `.codex/config.toml` — sandbox `workspace-write`, sin red, `approval_policy = "never"`.
- `.codex/rules/default.rules` — bloquea git que escribe, instalar, borrar, LaTeX (`codex execpolicy check`).
- `.codex/roles/{frontend,backend,terminal,qa-security}.md` — área de archivos y reglas de cada agente.
- `.codex/tasks/<id>.md` — encargos (ignorados por git). `.codex/reports/<id>.md` — informes (ignorados).

## 1. Planificar (Claude)
1. Confirma la rama: `git branch --show-current` (nunca `main`/`DEV`).
2. Divide la tarea por rol. **Dos agentes en paralelo solo si sus áreas de archivos no se pisan**
   (frontend ∥ backend sí; backend ∥ terminal solo si no comparten `internal/core`). `qa-security` va
   después de los que escriben, sobre su diff.
3. Si un rol depende de otro (frontend necesita un binding nuevo), fija el **contrato** en el encargo
   (nombre, firma, payload, evento) para que trabajen a la vez sin esperarse.
4. Escribe `.codex/tasks/<id>.md` con la plantilla de abajo. Corto: rutas y secciones de `docs/MAP.md`
   que leer, no copias de código.

```markdown
# <id>: <título>
Rol: <frontend|backend|terminal|qa-security>
## Objetivo
<2-4 líneas>
## Contexto que leer
- docs/MAP.md §…; archivos: …
## Contrato (si hay otro rol implicado)
- Binding `X(a) → T` / evento `y:z` = { … }
## Hecho cuando
- [ ] … (comportamiento verificable)
- [ ] tests: …
## Fuera de alcance
- …
```

## 2. Lanzar (desde la raíz del repo)
Un agente (en segundo plano con `run_in_background`, para no bloquear):
```bash
codex exec -s workspace-write -C "$PWD" -o .codex/reports/<id>.md \
  "Eres el agente del rol <rol>. Lee AGENTS.md, .codex/roles/<rol>.md y .codex/tasks/<id>.md y haz el encargo. Termina con el informe de AGENTS.md."
```
Varios a la vez: una llamada por rol en el mismo mensaje, cada una en segundo plano.
Seguir un encargo (correcciones del auditor): `codex exec resume --last "…"` o con el id de sesión.
Opcional `-m <modelo>` / `-c model_reasoning_effort="high"` para tareas difíciles.

## 3. Auditar (Claude, barato)
1. Lee **solo** `.codex/reports/<id>.md`.
2. `git status --short` y `git diff --stat`: ¿tocó solo archivos de su rol? ¿`wailsjs/`, `go.mod`, `.claude/`?
3. `git diff -- <archivos>` por partes, no todo de golpe.
4. Verifica tú (no te fíes del informe): `gofmt -l .`, `go vet ./...`, `go test ./...` desde `creative-ink/`.
5. Segunda opinión independiente: `codex review --uncommitted "Revisa según AGENTS.md: …"` o el rol
   `qa-security`. Para lo delicado (seguridad, concurrencia), además el agente `code-review` de Claude.
6. Fallos → nuevo encargo o `resume` con la lista concreta. Nunca arregles tú lo grande; lo trivial, sí.
7. Al terminar: resumen al usuario (qué cambió, verificación, riesgos), comandos que debe correr él
   (`wails dev`, `npm install`…) y el **commit propuesto** (sin atribuciones, reglas de `CLAUDE.md`).

## Nunca
- Lanzar con `--dangerously-bypass-*`, `-s danger-full-access`, `codex cloud` ni `codex apply`.
- Dejar que un agente haga commit, push, borre o instale: eso es del programador.

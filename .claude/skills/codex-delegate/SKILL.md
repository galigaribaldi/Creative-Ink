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

## 3. Auditar: por sprint (acordado el 2026-12-14, `CLAUDE.md` "Trabajo entre repositorios y sprints")
**Durante el sprint (por tarea, solo esto):** lee el informe y `git diff --stat`. ¿Se salió de su área, tocó
`wailsjs/`, `go.mod`, `.claude/`, o dejó tests en rojo? Si sí, se para y va el `resume`; si no, el programador hace el
commit propuesto y se sigue. **No** leas el diff ni repitas la verificación en cada tarea.

**Al cerrar el sprint (una vez, sobre `git diff <base>..HEAD`), los pasos de abajo**, en Creative-ink y también en
Memorandum-tex (desde aquí, sin escribir allí: `git -C ../Memorandum-tex …`, `cd ../Memorandum-tex/tools && go vet/test`,
informes en `../Memorandum-tex/.codex/reports/<sprint>-*.md`, segunda opinión con
`codex exec -s read-only -C ../Memorandum-tex`). Después: buzón de MAP §4.8 a `verificada` y el programador avanza el
commit fijo (`../Memorandum-tex-pin`).

1. Lee **solo** los informes del sprint (`.codex/reports/<id>.md`).
2. `git status --short` y `git diff --stat`: ¿tocó solo archivos de su rol? ¿`wailsjs/`, `go.mod`, `.claude/`?
3. `git diff <base>..HEAD -- <archivos>` **solo** de lo que señale la segunda opinión (paso 5, hazla antes) o de lo delicado
   (seguridad, procesos, firma, extracción, IPC), por partes.
4. Verifica tú (no te fíes del informe): `gofmt -l .`, `go vet ./...`, `go test ./...` desde `creative-ink/`.
5. Segunda opinión independiente sobre el rango del sprint: `codex exec -s read-only "Revisa <base>..HEAD según AGENTS.md: …"`
   o el rol `qa-security`. Para lo delicado (seguridad, concurrencia), además el agente `code-review` de Claude.
6. Fallos → nuevo encargo o `resume` con la lista concreta. Nunca arregles tú lo grande; lo trivial, sí.
7. Al terminar: resumen al usuario (qué cambió, verificación, riesgos), comandos que debe correr él
   (`wails dev`, `npm install`…) y el **commit propuesto** (sin atribuciones, reglas de `CLAUDE.md`).

## Nunca
- Lanzar con `--dangerously-bypass-*`, `-s danger-full-access`, `codex cloud` ni `codex apply`.
- Dejar que un agente haga commit, push, borre o instale: eso es del programador.
- Escribir en Memorandum-tex desde aquí: lo que haga falta va al buzón de MAP §4.8.

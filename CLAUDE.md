# Creative-ink — Contexto para Claude

Editor LaTeX de escritorio, nativo, ultraligero y modular, para **macOS, Linux y Windows** (Windows entró en el alcance el 2026-11-07).
Este repositorio es el **"Repo 1" (Core)**. Los plugins vivirán en repos externos más adelante.

Mapa de arquitectura y skills requeridas: @docs/MAP.md

## Stack
- **Backend:** Go con Wails v2. Tiene control total del sistema de archivos y de los subprocesos (compiladores LaTeX).
- **Frontend:** Svelte 5 (sintaxis runes: `$state`, `onclick`) + Vite 8, JavaScript (template `svelte` de Wails v2.17.1). Es solo interfaz y **no guarda estado crítico**. Montar con `mount()` de `svelte`, no con `new App()`.
- **IPC:** métodos de Go enlazados (bindings `window.go.main.App.*`) y eventos de Wails (`runtime.EventsEmit` / `EventsOn`).
- **Prohibido:** Electron o cualquier runtime pesado equivalente.

## Ubicación del código
- La app Wails vive en `./creative-ink/` (la genera `wails init -n creative-ink -t svelte`).
- La raíz del repo guarda la metadocumentación: `CLAUDE.md`, `docs/` y `.claude/`.

## Visión del MVP (Repo 1)
Un editor LaTeX funcional "al estilo VS Code": explorador de archivos, editor, compilación y vista previa.
- La compilación usa **latexmk** por defecto, con un motor seleccionable: `pdflatex`, `xelatex` o `lualatex`.
- La app debe **detectar** los motores instalados (health check en `internal/system/`) y **ofrecer instalarlos** si faltan. La instalación siempre la confirma el usuario.
- **Editor decidido:** CodeMirror 6 (sin `basicSetup`; las extensiones se eligen a mano en `Editor.svelte`).
- **Repositorio central** `My-Creative-Ink-Repository`: en el **primer arranque** el usuario elige "Solo para mí" (sus Documentos) o "Para todos los usuarios" (Documentos compartidos; no existe en Linux). Go calcula la ruta según el sistema operativo y guarda la elección en la configuración del usuario.
- **La raíz del repositorio es un lanzador:** cada sesión empieza en la pantalla de inicio. Un proyecto es una carpeta `<repo>/<Nombre-Normalizado>/`; los documentos rápidos van en `<repo>/tmp-Workspaces/unnamed-tmpN/`. Datos del editor en `<repo>/.creative-ink/`. Diseño completo en `docs/MAP.md` §4.6.
- **Un archivo activo por panel** (el usuario revirtió "sin pestañas" el 2026-11-11: llegarán pestañas por panel, MAP §4.4 #9 C1), más un **segundo panel opcional** para ver dos archivos lado a lado (⌘\). Se edita cualquier archivo de texto (`.tex`, `.bib`, `.sty`…). Se compila el **archivo principal** del proyecto si está definido (`.creative-ink-meta`); si no, el último `.tex` activo.
- **Visor PDF decidido:** PDF.js (`pdfjs-dist`) en `<canvas>`; el PDF lo sirve el middleware de Go (`preview.go`).
- Decisiones **pendientes** (no las asumas, espera instrucciones): modelo de plugins, migración a TypeScript, licencia y patrón final de IPC.

## Skills del proyecto (`.claude/skills/`)
- **`ui-svelte-architect`**: diseño de layouts y componentes Svelte 5 (ActionBar, Sidebar, Workspace, paneles) y estado del frontend sin sobrecargar el IPC. Úsala para cualquier trabajo de UI. Para verificar: `node .claude/skills/ui-svelte-architect/scripts/check-svelte.mjs` (solo lectura).
- **`go-wails-ipc-bridge`**: backend en Go para Wails: fachada `App`, bindings y eventos, tareas asíncronas sin bloquear el IPC, resultados frente a errores y data races. Úsala para cualquier cambio en `app.go` o `internal/*`.
- **`latex-toolchain-orchestrator`**: compilación con latexmk: resolución de binarios TeX, ejecución segura sin shell, timeouts, selección de motor y extracción de errores de TeX. Úsala para cualquier cambio en `internal/compiler/`.
- **`codex-delegate`**: delegar trabajo de implementación a los agentes de Codex y auditarlo (ver abajo).

## Agentes de Codex (desde el 2026-12-02)
**Codex escribe el código; Claude y el programador lo auditan.** Así se ahorran tokens de Claude.
- **`AGENTS.md`** (raíz): instrucciones de Codex. Fuente de verdad: este archivo y `docs/MAP.md`. Incluye los comandos prohibidos, los archivos que no se tocan (`wailsjs/`, `go.mod`/`go.sum`, `package.json`, `.claude/`, `.codex/`, `CLAUDE.md`), la verificación permitida y el formato del informe final (con un commit propuesto, sin atribución).
- **`.codex/config.toml`**: `workspace-write`, sin red, `GOFLAGS=-mod=readonly`, `GOPROXY=off`. `approval_policy` lo fija la política de la empresa (`on-request`). Solo se carga si el proyecto es de confianza en `~/.codex/config.toml`.
- **`.codex/rules/default.rules`**: `prefix_rule … forbidden` para git que escribe, instaladores (npm, go get/mod tidy/work, brew, tlmgr, sudo, curl…), wails init/dev/build, compiladores LaTeX y borrado (`rm`). Se comprueba con `codex execpolicy check --rules .codex/rules/default.rules <comando>`.
- **Cuatro roles (`.codex/roles/`)**: `frontend` (`frontend/src/**`), `backend` (`*.go` de la raíz e `internal/{core,compiler,config,system,integrations}`), `terminal` (`internal/ci/**`, `core/terminal*`, `output_spool.go`, `proctree_*`, `open_terminal*`) y `qa-security` (solo tests y `testdata/`; informa los bugs con tests y `t.Skip("BUG: …")`).
- **Flujo (skill `codex-delegate`)**: encargo en `.codex/tasks/<id>.md` → `codex exec -s workspace-write -C "$PWD" -o .codex/reports/<id>.md "…"` en segundo plano (varios roles en paralelo si no comparten archivos) → Claude audita (informe, `git diff`, `gofmt`/`vet`/`test`, `GOOS=windows vet`) → el programador hace los commits. `.codex/tasks/` y `.codex/reports/` están en `.gitignore`.
- **Nunca**: `--dangerously-bypass-approvals-and-sandbox`, `-s danger-full-access`, `codex cloud`, `codex apply` (denegados en `.claude/settings.json`). `codex review --uncommitted` no admite instrucciones propias: para revisar con criterio, `codex exec -s read-only`.
- La skill `watermarks-remover` es para textos literarios: **no** se usa con código.

## Trabajo entre repositorios y sprints (acordado el 2026-12-14)
Creative-ink (este repositorio) y **Memorandum-tex** (`../Memorandum-tex`, catálogo de plantillas y librería Go `tools/`) avanzan **en paralelo**, cada uno con su Codex. **Creative-ink es el auditor de los dos.**
1. **Un escritor por repositorio.** En Creative-ink escribe su Codex (roles de `.codex/roles/`); en Memorandum-tex, el Codex de ese repositorio, lanzado por el programador. Claude, desde aquí, **nunca escribe** en Memorandum-tex: lo lee con `git -C ../Memorandum-tex log|status|diff --stat` y lo verifica al cerrar el sprint.
2. **Buzón de solicitudes.** Lo que Creative-ink necesita de Memorandum-tex se escribe **aquí**, en MAP §4.8 "Buzón: solicitudes a Memorandum-tex" (id `R<n>`, estado, sprint). El programador lo traslada al planificar el sprint; Memorandum-tex lo incorpora a su `docs/integracion-creative-ink.md` y responde con el id. Su Codex puede **leer** el buzón, nunca escribir aquí.
3. **Contrato congelado durante el sprint.** Creative-ink compila contra un **commit fijo** de Memorandum-tex, nunca contra su árbol vivo: `go.work` (ignorado) usa el *worktree* `../../Memorandum-tex-pin/tools` (desde `creative-ink/`). El programador lo crea y lo avanza al cerrar cada sprint de Memorandum-tex: `git -C ../Memorandum-tex worktree add ../Memorandum-tex-pin <commit>` → `git -C ../Memorandum-tex-pin checkout --detach <commit nuevo>`. Nadie edita el *worktree* fijo. Commit fijo actual: **`db2bf28`** (base del S1, 2026-12-14).
4. **Auditoría al cerrar el sprint, no por cada avance.** Durante el sprint: cada tarea termina con la verificación propia de Codex y un commit propuesto que el programador hace en la rama de trabajo (sin auditar). Claude solo hace la comprobación barata: informe + `git diff --stat` (¿se salió de su área?, ¿tests en rojo?) y para si algo falla. **Al cerrar el sprint**, una sola auditoría sobre el rango del sprint (`git diff <base>..HEAD`) de cada repositorio: (a) `gofmt`/`vet` (darwin, linux, windows)/`test -race`; (b) segunda opinión con `codex exec -s read-only` (aquí el rol `qa-security`; en Memorandum-tex con `-C ../Memorandum-tex`); (c) Claude lee solo lo señalado y lo delicado (seguridad, procesos, firma, extracción, IPC). Luego `--ff-only` a `DEV` y se avanza el commit fijo.
5. **Cada repositorio mantiene su documentación** (Tríada) en el mismo commit que el cambio. Los informes de Codex de Memorandum-tex van en su `.codex/reports/<sprint>-<id>.md` (ignorado por git) para que Claude los lea desde aquí.

## Reglas de trabajo (OBLIGATORIAS)
Las hace cumplir `.claude/settings.json`. Aun así, respétalas aunque un permiso falte:
1. **Git:** NO ejecutar `git add`, `git rm`, `git commit`, `git push` ni nada que publique ramas o reescriba historia. Solo se permiten `git checkout`/`switch`/`stash`/`branch`, y siempre **con autorización previa**. Lectura (`status`, `diff`, `log`) libre.
2. **Instalación, instanciación y arranque:** NO ejecutar `wails init/dev/build`, `npm install/run`, `go get/install/mod tidy`, `brew`, `tlmgr`, `sudo`, ni compiladores LaTeX. **El programador ejecuta esos comandos.** Claude escribe el código y le dice exactamente qué comando correr.
3. Sí se permite verificar sin efectos externos: `go build`, `go vet`, `gofmt`, `wails doctor`.
4. Idioma de comunicación: **español**. Código e identificadores: inglés.
5. **Mensajes de commit:** NO agregar la línea `Co-Authored-By` ni ninguna otra atribución a Claude en los mensajes de commit que se propongan. Formato: prefijo convencional (`feat`, `fix`, `build`, `chore`…) y mensaje en español.
6. **Ramas (acordado el 2026-11-08), tres niveles:**
   - **`main`**: versión estable. Solo recibe `DEV` cuando una etapa está probada.
   - **`DEV`**: integración. Recibe las ramas de trabajo terminadas.
   - **`DEV-feat-<Tema>`**: ramas de trabajo, que **nacen siempre de `DEV`**. Ahí se escriben los cambios y se proponen los commits.
   - Integración siempre con *fast-forward* (`git merge --ff-only`), para que la historia siga lineal. Al integrar, la rama de trabajo se borra.
   - **Ramas (2026-12-22):** `DEV-feat-Plantillas` (Sección 25, C0) y `DEV-feat-Terminal-PTY` (Sección 26) están terminadas; la PTY se integra en `DEV` con `--ff-only` (`f644922`) y las dos se borran. **Siguiente rama de trabajo:** la del catálogo, `DEV-feat-Catalogo-C2`, nacida de `DEV`. `main` sigue en `00e6166` (secciones 1–24) hasta que el programador pase `DEV` a `main`.
   - **Identidad de git (2026-11-15):** todos los commits son de `galigaribaldi <galigaribaldi@live.com>` (fijado con `git config --local`). 16 commits del 2026-11-08 hechos con otra cuenta se reescribieron con `git filter-branch` y se subieron con `--force-with-lease`: **los hashes anteriores a esa fecha de reescritura ya no existen** (p. ej. `32ad4e7` es ahora `088c89e`).
   - Antes de proponer commits, confirma la rama con `git branch --show-current`. Si es `main` o `DEV`, propón primero crear o cambiar a la rama `DEV-feat-…` correspondiente.

## Gotchas técnicos
- **Svelte 5 (runes):** en `<!-- svelte-ignore a, b -->` los códigos se separan con **coma**. Después de un espacio, el compilador trata el resto como comentario.
- **Svelte 5:** no llames `state` (ni `props`, `derived`, `effect`) a una prop o variable si usas la runa correspondiente: `$state` se interpretaría como un *store*.
- **pdfjs-dist 6.5, renderer worker:** se pinta en un Web Worker propio (`GlobalWorkerOptions.rendererSrc`), uno por documento, que termina `loadingTask.destroy()`. No vuelvas a poner `disableWorkerRendering: true`: el pintado volvería al hilo de CodeMirror.
- **Compilación automática apagada por defecto** (`compile.auto`, `internal/config`). Lee y escribe la configuración solo a través del servicio (`GetConfig`/`SetConfig`, `ci config`), nunca de `settings.json` o `.creative-ink-meta` a mano. Las peticiones del temporizador van con `RequestCompile('auto')`; las del usuario, con `'manual'`.
- **Confianza en el `.latexmkrc` (Sección 21):** nunca lances latexmk sin pasar por la confianza. El Scheduler y `ci` ya lo hacen: `compileOptionsFor(dir)` pone `-norc` con `compiler.WithCompileOptions`. Una carpeta `untrusted` jamás se compila automáticamente. Las decisiones solo cambian con `TrustProject`/`UntrustProject` o `ci trust`.
- **Comandos `ci`:** se declaran en `internal/ci/registry.go` y solo ahí. `ci help`, la guía (`ci guide`) y el Tab de la Terminal CI salen de ese registro: un comando fuera de él no existe para el usuario.
- **Procesos externos que se puedan cancelar** (latexmk, herramientas de `ci`): usa `system.KillTreeOnCancel(cmd)`; si no, cancelar deja huérfanos a xelatex/biber.
- **pdfjs-dist 6:** `PDFDocumentProxy.destroy()` **no existe**. Se libera con `doc.loadingTask.destroy()` (vía `releasePdf()` en `src/lib/pdf.js`). Usa siempre el `PDFWorker` compartido: sin él, cada documento crea un Web Worker nuevo.
- **fsnotify en macOS (kqueue):** abre un descriptor por carpeta **y por archivo** vigilado, y no es recursivo. Respeta `maxWatchedDirs` y los filtros de `isIgnoredEntry`; nunca vigiles carpetas de build ni `node_modules`.
- **pdfjs-dist 6 por rangos:** `disableAutoFetch: true` **exige** `disableStream: true`. Sirve siempre instantáneas inmutables (`?v=`), nunca el `<doc>.pdf` que latexmk reescribe. En Linux sin `-tags webkit2_41`, Wails no pasa cabeceras: no hay rangos (se descarga entero).
- **Terminal integrada (`RunTerminalCommand`):** es la **única** excepción a "nunca `sh -c`" y es ejecución arbitraria por diseño. En Windows la línea es `cmd.exe /d /s /c "<comando>"` (`core.cmdLine`): sin `/s`, `cmd` rompe los comandos que empiezan con comillas. La terminal nativa (`OpenSystemTerminal`, `ci terminal`) nunca recibe texto de la UI: solo la carpeta abierta, que elige Go. Pásale solo lo que el usuario escribió en la terminal; nunca construyas comandos a partir de documentos, logs o nombres de archivo, y nunca uses `{@html}` con contenido externo.
- **Terminal PTY (`lib/shells.svelte.js`, `ShellView.svelte`):** la salida **nunca** pasa por `$state`: un solo listener de `shell:data`/`shell:exit` para todas las sesiones, despachado por id con un `Map`, directo a `term.write`, y `AckShell` en el callback de `write` (sin él, Go deja de leer a los 256 KB). Los paneles de terminal nunca van en `{#if}` (se perdería la pantalla): se ocultan con CSS y un panel oculto no hace fit. `ResizeShell` solo desde `term.onResize`. La PTY **solo** recibe lo que da `term.onData`; los enlaces de la salida nunca navegan el WebView. `terminal.shell` y las demás `terminal.*` son **solo de la capa del usuario** (un proyecto clonado nunca elige qué programa se ejecuta).
- **macOS necesita el menú nativo (`menu.go`):** sin el rol Edición, ⌘C/⌘X/⌘V no funcionan en WKWebView. Los atajos de la app viven en `App.svelte` (`runCommand`) y hacen `preventDefault`, así el menú no los repite. En Linux y Windows no se crea menú.
- **Archivos de texto:** Go solo abre UTF-8 sin bytes nulos y de hasta 8 MB (`FileManager.LoadText`). Nunca abras un archivo que el puente pueda alterar: el autoguardado lo reescribiría.
- **Editor dividido:** un mismo archivo nunca puede estar en los dos paneles (los autoguardados se pisarían). Usa siempre `openFile()` de `actions.js`; no asignes `workspace.currentFilePath` directamente desde otros módulos.
- **Objetivo de compilación (Sección 23):** sin archivo principal, Go compila `core.RootDocumentFor(carpeta, último .tex)` (un capítulo compila el `main.tex` de su documento), calculado al abrir el archivo (`App.texTarget`). La UI lo refleja con `WorkspaceState.compileTarget` / `OpenedFile.compileTarget`; nunca lo recalcules en Svelte.
- **Abrir una carpeta puede fallar:** `App.setWorkspace`/`setWorkspaceMode` devuelven un error si otra ventana tiene esa carpeta abierta (bloqueo en `locks/`). Toda vía nueva para abrir una carpeta debe propagar ese error, nunca ignorarlo.
- **Varias instancias:** escribe `settings.json` **solo** con `core.UpdateSettings` (bloqueo entre procesos). Cualquier archivo compartido nuevo que se lea, modifique y reescriba necesita `core.LockFile`.
- **Arrastres del sistema (`drop:paths`):** Go recibe las rutas; la UI solo recibe un id (salvo archivos de la carpeta abierta). No pongas `stopPropagation` a un `drop` con archivos: en Windows, Wails necesita el evento. En macOS, los arrastres internos de la página llegan a `onFileDrop` con una ruta vacía: ignóralos.
- **Ubicación del proyecto (Sección 23, §4.7):** la decide Go al cambiar de carpeta (`core.ClassifyLocation`, en `App.setWorkspace`). Los textos de los avisos viven **solo** en `core/location_messages.go`; no los escribas en Svelte. Toda vía nueva para abrir una carpeta (importar, guardar proyecto como…) debe pasar antes por `core.CheckProjectFolder`.
- **Convención de nombres:** todo lo que crea el editor usa `-` en lugar de espacios y sin acentos (`core.Slugify`). Nunca crees carpetas o archivos con espacios.
- **Dependencias del frontend:** `npm install` se ejecuta **siempre en `creative-ink/frontend/`**. En `creative-ink/` crea un `package.json` y un `node_modules` sueltos (ya pasó una vez).

## Estado actual (actualizar al cerrar cada sección)
Secciones 1–24: **integradas en `main` y `DEV`**: 1–20 hasta `088c89e` (2026-11-08; antes `32ad4e7`, hash reescrito el 2026-11-15) y 21–24 hasta `00e6166` (2026-11-15). Secciones 25 (C0) y 26 (PTY): **solo en `DEV`** (hasta `f644922`, 2026-12-15). El detalle de cada sección está en `docs/MAP.md` y en el historial de git (`git log --oneline`).

### Secciones integradas
| # | Sección | Dónde está documentada |
|---|---------|------------------------|
| 1 | Infraestructura y puente IPC (validada con `wails dev` el 2026-11-04) | MAP §2, §3 |
| 2 | Health check de LaTeX y perfil de hardware (validada el 2026-11-05) | MAP §4, §4.1 |
| 3 | Editor CodeMirror 6 con autoguardado (validada el 2026-11-05) | MAP §4.2 |
| 4 | Pipeline de compilación con latexmk | MAP §4.3 |
| 5 | Visor PDF.js en `<canvas>` | MAP §4.3 |
| 6 | Guardado y compilación desacoplados (Scheduler y eventos) | MAP §4.3 |
| 7 | Layout ActionBar \| Sidebar \| Workspace | MAP §1 |
| 8 | Carpetas, archivos y explorador | MAP §4.3.1 |
| 9 | Repositorio central multiplataforma y primer arranque | MAP §1 |
| 10 | Archivo principal (`.creative-ink-meta`) | MAP §4.3.2 |
| 11 | Explorador reactivo (fsnotify) | MAP §4.3.3 |
| 12 | Cmd/Ctrl+S, debounces y cierre seguro | MAP §4.2 |
| 13 | Visor PDF por rangos HTTP e instantáneas inmutables | MAP §4.3 |
| 14 | Disparador adaptativo y sin recarga si el PDF no cambió | MAP §4.5 |
| 15 | Terminal integrada | MAP §4.3.4 |
| 16 | SyncTeX bidireccional | MAP §4.3.5 |
| 17 | Terminal híbrida con comandos `ci` | MAP §4.3.6 |
| 18 | Estructura del repositorio (`.creative-ink/`, `tmp-Workspaces/`) y pantalla de inicio | MAP §1, §4.6 (paso 1) |
| 19 | Comandos básicos de editor, archivos de texto, ⌘N, menú de macOS y editor dividido | MAP §4.2 |
| 20 | Escalabilidad: configuración por capas (`compile.auto` apagado), PDF en un worker, detector de proyecto grande, cancelación acotada, terminal en disco | MAP §4.3, §4.3.6, §4.5, §4.6 (paso 2) |
| 21 | Confianza en el `.latexmkrc` (`-norc`, `ci trust`, banner) y migración visual a los tokens de diseño | MAP §4.3.6, §4.6 (paso 3); skill `ui-svelte-architect` |
| 22 | Registro de comandos `ci`, `ci guide`, Tab en la Terminal CI, plantillas de proyecto; Terminal CI y Shell separadas | MAP §4.3.6, §4.6 (paso 4) |
| 23 | Proyectos fuera del repositorio: ubicación y git, importar (colecciones, `COPIA-DE-GIT.md`), modo colección, arrastrar desde el sistema, pantalla de inicio cerrable, nueva ventana y bloqueo por proyecto, ⌘N sin título | MAP §4.7 |
| 24 | Rediseño de UI/UX: divisores, vista previa continua con zoom (pdf.js `PDFViewer`), buscar en el proyecto, pestañas, tres modos de editor, Multiventana con 4 paneles acoplables, crear y mover en el explorador, zoom ⌘+/⌘- | MAP §4.4 (#9) |
| 25 | Prerrequisitos del catálogo (C0, solo en `DEV`): confianza por origen de la plantilla, `go.work` ignorado, tipos `enum`/`list` y `templates.sources` solo de usuario, detección de motores y `HasFiles`, comillas en `ci`, `compile.engine` (`afa1521`; `AppVersion = "1.0.0"`), Biber/BibTeX en `ci compile completo`, tests sin red en `creative-ink/integrationtest/` (C0 #7, `8e042f1`), diseño C1 (`7bbd111`) | MAP §4.8 |
| 26 | Terminal real (PTY + xterm.js; solo en `DEV`): perfil de Terminal.app, hasta 8 sesiones en grupos de 4 paneles, Terminal CI y Terminal lado a lado, avisos de ubicación en el historial de la Terminal CI (`clear`/`cls`), tema de la salida de `ci` | MAP §4.3.4 |

### Importar: copia exacta / copia parcial (2026-12-30, rama propuesta `DEV-feat-Importar-copia-exacta`; pendiente de commits y de probar en `wails dev`)
Hecho por Claude (sin Codex, por petición del usuario). El diálogo de importación elige **Copia parcial** (por defecto) o **Copia exacta** (idéntica, con `.git` y la memoria de los agentes de IA); el `.latexmkrc` se lee como texto para guardar su motor en la capa del proyecto y explicar los fallos. Detalle en MAP §4.7 ("Copia exacta y copia parcial"). No se tocó la copia de la tesis del probador ni `stash@{0}`.
**Segunda tanda (misma rama, 2026-12-30):** secretos fuera de la copia por defecto (`core.IsSensitiveFile`, casilla en la copia exacta), aviso de rutas a la carpeta original, aviso de Git LFS y consejo de git sin `git add -A`; `ci compile borrador`, `ci compile solo <archivo>` (exige `\include`) y `ci clean tikz` (prefijo de `\tikzexternalize`, solo figuras con `.md5`) ya son universales (`core.ScanTeXStructure`; el Makefile de la tesis es solo referencia); `.auxlock` y `-SAVE-ERROR` ocultos en el explorador. Detalle en MAP §4.3.6 y §4.7.
**Tercera tanda (misma rama, 2026-12-30): arreglos #1–#8 de la auditoría Ponytail** (`.codex/reports/ponytail-audit.md`): guardar no pisa un cambio externo (`changedOnDisk`), el visor recarga el PDF compilado fuera de la app (`onPDFChanged`), las opciones de compilación (`-norc`) se leen con el candado tomado (`WithCompileOptionsFunc`), `MoveEntry` conserva los archivos conocidos, `setDocument` rechaza una carpeta obsoleta, guardado con `fsync` y permisos conservados, `settings.json` corrupto se aparta a `.bad`, parser de plist acotado y `ci clean all` conserva el `.bbl` sin `.bib`. **Cuarta tanda (misma rama, 2026-12-30): resto de la auditoría** (#8b, #9–#20, T2, T4, T5): la copia omite los archivos que desaparecen y se detiene con uno ilegible; un autoguardado tardío no recrea un archivo movido o borrado (`errFileGone`); `ci compile` valida el nombre; las opciones y la marca de los diagnósticos se toman con el candado de compilación, cuya espera se puede cancelar; `lastDuration` solo tras un éxito; reintento del rename en Windows; más archivos con secretos; raíz de importación que es un enlace; `ci clean tikz` exige el `.dpth`; diagnósticos de 79 bytes y `Fatal error` sin duplicar; pista de `$force_mode`; `ci trust status` explica su hash. #17 (bloqueo por ruta exacta) y T4 (el editor no añade espacios) quedan documentados sin cambio de código. **T1 (`--shell-escape`) y T3 (pausa por documento pesado) siguen sin hacer por decisión del usuario.**

### Pendiente: pruebas de rendimiento con la tesis (antes `DEV-feat-Rendimiento-latex`)
Pruebas de rendimiento con la tesis (unas 200 páginas, imágenes pesadas, TikZ, bibliografía) antes de pasar a otra cosa. El plan de medición está en `docs/MAP.md` §4.5 ("Cómo medir antes de decidir").
- [ ] Programador: reiniciar `wails dev` y probar la Sección 20: abrir sin compilar (PDF `cached`), `ci config autocompile on|off`, ⌘S, `ci compile completo` con progreso y "Salida completa", el aviso "⚠ Proyecto grande" y escribir con la vista previa recargándose
- [ ] Medir: `durationMs` (primera e incrementales), CPU mientras se escribe, tiempo de carga y de dibujo del PDF, y memoria del WebView tras 20 compilaciones
- [ ] Ajustar con esos datos los umbrales del detector (`core/project_health.go`) y de la cancelación (`compiler/scheduler.go`)

### Catálogo de plantillas (Sección 25 en adelante)
C0 está completo (tabla de arriba). Falta **`info.productVersion` en `wails.json`** (lo añade el programador) y probar `compile.engine` en `wails dev`. Las decisiones del usuario (2026-11-15, 2026-12-13) y el diseño C1 están en MAP §4.8; las notas vigentes de Memorandum-tex están en `Memorandum-tex/docs/` (`docs/Integration/` de este repositorio está desfasada: borrarla o ignorarla, decide el programador). **Memorandum-tex (2026-12-22):** R1–R4 entregadas; faltan R5–R7 (`catalogtest`, `client`, `cmd/inkt`), que bloquean C2. Lo que no depende de ellas se adelanta en `DEV-feat-Catalogo-C2`: nombres reservados (`plantillas-Memorandum-tex`, `plantillas-externas`), `ProjectMeta.Template` (`-no-shell-escape`; externas solo desde la Terminal CI) y los avisos `template-created`/`template-external`.

### Plan por sprints (acordado el 2026-12-14; reglas en "Trabajo entre repositorios y sprints")
| Sprint | Creative-ink | Memorandum-tex (en paralelo) | Cierre (sincronización) |
|---|---|---|---|
| **S1** | ✅ C0 #4 (`afa1521`; falta `info.productVersion` en `wails.json`) · ✅ C0 #7 (`8e042f1`) · ✅ C1 diseño del catálogo (`7bbd111`; pendiente de revisión del programador) · decidir `docs/Integration/` | ✅ R1 (`7c61961`) · ✅ R2 (`f62bc67`) · ✅ R3 (`e11b307`) · ✅ R4 (`f33b3a4`) · M2 pasos 6–8: `catalogtest` firmado, `client`, `cmd/inkt` (R5–R7) | Auditoría de los dos rangos · tag o commit de `tools/` · avanzar el commit fijo · integrar en `DEV` |
| **S2** | ✅ Terminal PTY (`edbf972`, `f644922`) · `DEV-feat-Catalogo-C2`: nombres reservados, origen de la plantilla y avisos (no depende de R5–R7) | M3 componentes y M4 piloto `ensayo` | El piloto pasa la validación de Creative-ink |
| **S3** | C2 `ci templates list/search/info/refresh` · C3 `get`/`new` y asistente "Nuevo proyecto" · vista previa P1 | M5 resto de plantillas | Prueba en `wails dev` con el piloto |
| **S4** | C4 `update`/`remove`/`sources` · C5 catálogo real | M6 tesis · M7 publicación firmada | Integración en `main` |
Después: el resto de "Pendientes". Pruebas de rendimiento con la tesis cuando el programador las haga (no bloquean).

### Pendientes (siguientes secciones; no empezar sin confirmación)
- **§4.7 Fase 3 — Guardar en otra ruta:** "Guardar proyecto como…", la pregunta al guardar como un proyecto de varios archivos y "Mover al repositorio".
- **Arrastrar pestañas entre paneles** (aplazado en la Sección 24).
- **§4.6 paso 5 — Host de plugins** (JSON-RPC por stdio; el modelo de plugins sigue sin decidir).
- **Configuración:** capa del repositorio (`.creative-ink/config.json`) y claves nuevas (el motor ya existe: `compile.engine`): límite de tiempo configurable (hoy 60 s fijos), modo borrador para las compilaciones automáticas.
- **Decisión abierta:** ofrecer o no `--shell-escape` (externalización de TikZ).
- **Escalabilidad (§4.5):** prioridad baja para latexmk (`nice`), valores por defecto según el hardware, progreso de latexmk en la compilación automática.
- **UI:** cambiar el repositorio desde la UI (hoy hay que borrar `settings.json`); un selector de tema claro/oscuro.
- **Catálogo de plantillas (MAP §4.8):** ver "Catálogo de plantillas" y el plan por sprints, arriba.
- **Paneles y pestañas (`panes.svelte.js`, hasta 4: `p1…p4`):** estado solo del frontend; abre archivos siempre con `openFile()` (respeta "un archivo nunca en dos paneles") y enfoca con `focusPane()` (sincroniza el documento activo de Go con `SetActiveDocument`). No asignes `panes.files[…]` desde componentes. El editor reutiliza el estado guardado de una pestaña solo si el texto del disco no cambió.
- **Layout de Multiventana (`lib/layout.js`):** los paneles y el visor se pintan una vez y solo cambian de rectángulo; nunca los metas en `{#if}` ni los vuelvas a ordenar en el DOM (se volverían a montar CodeMirror y PDF.js). Antes: layout rígido. Sin divisor Editor | Vista previa ni en el panel inferior; visor PDF de una página, sin zoom ni scroll continuo, fijo a la derecha; como mucho dos archivos a la vista (revisar con el usuario la decisión "sin pestañas").
- **Windows:** Job Objects para que la shell de la terminal mate a todos los nietos (latexmk y `ci` ya usan `taskkill /T`); compilar en Linux con `-tags webkit2_41` para tener rangos HTTP.

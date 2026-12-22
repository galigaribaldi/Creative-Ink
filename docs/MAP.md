# Creative-ink — Mapa de arquitectura y skills

## 1. Mapa de directorios (objetivo)

```
Creative-Ink/                     ← raíz del repo (metadocumentación)
├── CLAUDE.md                     ← contexto persistente para Claude
├── .claude/settings.json         ← permisos (qué puede y no puede ejecutar Claude)
├── .claude/skills/ui-svelte-architect/ ← skill de diseño UI (SKILL.md + scripts/check-svelte.mjs)
├── .claude/skills/go-wails-ipc-bridge/ ← skill de backend Go/Wails (fachada, eventos, async)
├── .claude/skills/latex-toolchain-orchestrator/ ← skill de compilación con latexmk
├── docs/MAP.md                   ← este archivo
├── docs/WORKFLOW_BLUEPRINT.md    ← la metodología de trabajo (Tríada, contrato IPC, deuda técnica), generalizada para otros proyectos
└── creative-ink/                 ← app Wails (generada por `wails init`)
    ├── main.go                   ← arranque de Wails: ventana, assets, Bind(&App{})
    ├── app.go                    ← struct App: ÚNICA fachada IPC expuesta al frontend
    ├── window_theme.go           ← color nativo de la ventana = --surface-base del tema del sistema (sin destello al arrancar)
    ├── menu.go                   ← menú nativo (solo macOS): Archivo, Edición (portapapeles), Buscar, Ver, Ventana → evento menu:command
    ├── registry_app.go           ← ListTerminalCommands, guía en la vista previa (preview:show), CreateProjectFromTemplate
    ├── explorer_app.go           ← CreateFolder/CreateFile: crear desde el explorador (nombre normalizado, sin reemplazar)
    ├── window_app.go             ← NewWindow (⇧⌘N: otra instancia) y bloqueo por proyecto entre ventanas (locks/)
    ├── drop_app.go               ← arrastrar desde el sistema (OnFileDrop → drop:paths), InspectDrop, OpenBlankDocument (✕ de la pantalla de inicio)
    ├── import_app.go             ← InspectImport/ImportProject/CancelImport/OpenImportInPlace: importar en segundo plano (import:progress, import:finished)
    ├── trust_app.go              ← confianza en el .latexmkrc: TrustProject/UntrustProject, -norc, evento trust:changed
    ├── config_app.go             ← GetConfig/SetConfig, cerrojo de compile.auto, vista previa del PDF existente (sin compilar)
    ├── health_app.go             ← detector de proyecto grande: análisis con debounce → evento project:health (solo avisa)
    ├── shell_app.go              ← pestaña "Terminal": OpenShellSession/WriteShell/ResizeShell/AckShell/CloseShellSession, GetTerminalAppearance, eventos shell:data/shell:exit
    ├── preview.go                ← middleware del AssetServer: sirve el PDF en /__preview/document.pdf
    ├── wails.json                ← configuración del proyecto Wails
    ├── go.mod
    ├── internal/                 ← lógica Go no importable desde fuera del módulo
    │   ├── ci/
    │   │   ├── registry.go       ← registro de comandos (CommandDef): Run, ci help, Info() para el autocompletado, RequiresTrust
    │   │   ├── guide.go          ← ci guide: guía .tex generada del registro y compilada → vista previa
    │   │   ├── status.go         ← ci status: ubicación, git, sincronización, objetivo, confianza y avisos
    │   │   └── ci.go             ← comandos internos `ci` de la terminal híbrida (traducción del Makefile, sin shell ni make)
    │   ├── config/
    │   │   └── config.go         ← servicio de configuración: registro de claves tipadas y capas (por defecto < usuario < proyecto)
    │   ├── compiler/
    │   │   ├── orchestrator.go   ← CompileLaTeXContext: latexmk -xelatex -synctex=1 con timeout/cancelación, PATH de TeX, errores del .log
    │   │   ├── synctex.go        ← SyncTeXForward/Backward: CLI synctex view/edit y parseo de su salida
    │   │   ├── manual.go         ← RunPasses: secuencias de herramientas (xelatex, bibtex…) con el candado de compilación
    │   │   └── scheduler.go      ← Scheduler: compilación en segundo plano, una a la vez, juntando ráfagas
    │   ├── core/                 ← dominio: proyectos, archivos, (futuro) plugins
    │   │   ├── file_manager.go   ← FileManager: guardado atómico (tmp + rename) y carga de documentos
    │   │   ├── workspace.go      ← ScanTree, ResolveInFolder, DefaultTeXFile, IsEditableFile
    │   │   ├── settings.go       ← <UserConfigDir>/creative-ink/settings.json: repositorio, autoCompile y recientes (UpdateSettings no pisa otros campos)
    │   │   ├── repository.go     ← estructura del repositorio, Slugify, CreateProject, CreateQuickDoc, StaleQuickDocs
    │   │   ├── hide_{windows,other}.go ← ocultar .creative-ink en Windows (atributo hidden)
    │   │   ├── templates.go      ← ListTemplates/CreateProjectFromTemplate: plantillas del repositorio y del usuario
    │   │   ├── trust.go          ← GetTrustStatus/TrustProject/UntrustProject: hash SHA-256 del .latexmkrc en settings.json
    │   │   ├── project_meta.go   ← <carpeta>/.creative-ink-meta: archivo principal del proyecto (ruta relativa)
    │   │   ├── watcher.go        ← FolderWatcher (fsnotify): cambios externos con debounce; TreeSignature
    │   │   ├── pdf_snapshots.go  ← PDFSnapshots: copias inmutables y versionadas del PDF para la vista previa
    │   │   ├── terminal*.go      ← ExecuteCommand(Context|Stream): sh -c / cmd /c, 30 s, sin stdin, grupo de procesos, salida limitada (+ copia al spool)
    │   │   ├── output_spool.go   ← OutputSpool: salida completa de cada comando de la terminal en disco (temporal, 8 ejecuciones), lectura por trozos UTF-8
    │   │   ├── project_health.go ← AnalyzeProject: demasiados archivos, archivos muy llenos, demasiadas imágenes
    │   │   ├── build_inputs.go   ← AffectsBuild: ¿guardar este archivo cambia el PDF? (familia TeX o INPUT de <doc>.fls)
    │   │   ├── search.go         ← SearchFolder: buscar texto en los archivos del proyecto (filtros del explorador, límites, Aa / palabra / regex)
    │   │   ├── collection.go     ← modo colección: DetectCollection, RootDocumentFor (el documento raíz más cercano al archivo abierto)
    │   │   ├── filelock*.go      ← LockFile/TryLockFile entre procesos (flock / LockFileEx): settings.json y copias en curso
    │   │   ├── copytree.go       ← CopyTree: copia común de plantillas e importaciones (sin enlaces, sin auxiliares, .git opcional, permisos, cancelable)
    │   │   ├── import.go         ← InspectImport (tamaño, documentos, colección, git, referencias externas) y FinishImport
    │   │   ├── location.go       ← ClassifyLocation (repositorio / documento rápido / externa), FindGitRoot, SyncService, CheckProjectFolder (carpetas demasiado amplias)
    │   │   └── location_messages.go ← set de mensajes por defecto sobre la ubicación (externa, externa con git, sincronizada, copia de git)
    │   ├── shell/                ← terminales reales (PTY) de la pestaña "Terminal", sin Wails
    │   │   ├── manager.go        ← Manager: hasta 8 sesiones, salida en lotes (16 ms / 64 KB), control de flujo (pausa a 256 KB sin confirmar, sigue a 64 KB)
    │   │   ├── pty_unix.go       ← creack/pty, sesión y grupo de procesos propios; cerrar = SIGHUP al grupo
    │   │   ├── pty_windows.go    ← ConPTY (Windows 10 1809+) + Job Object: cerrar mata a todos los procesos de la shell
    │   │   ├── resolve.go        ← qué shell: terminal.shell (ruta absoluta) o la del sistema ($SHELL -l, PowerShell -NoLogo)
    │   │   ├── env.go            ← entorno de una terminal interactiva (TERM real, PATH con TeX y Homebrew)
    │   │   └── appearance*.go    ← perfil de Terminal.app (com.apple.Terminal.plist, bplist.go, fontname.go) → fuente, tamaño, colores y cursor
    │   └── system/               ← entorno: health check de LaTeX y detección/instalación de motores
    │       ├── health.go         ← HealthStatus: herramientas de LaTeX, hardware y repositorio
    │       ├── platform.go       ← RepositoryOptions por SO, parser de XDG user-dirs; RepositoryName = My-Creative-Ink-Repository
    │       ├── appearance_<os>.go ← SystemPrefersDark: apariencia del sistema al arrancar (defaults, registro, gsettings)
    │       ├── proctree_{unix,windows}.go ← KillTreeOnCancel: cancelar mata el árbol entero (latexmk → xelatex/biber)
    │       ├── reveal.go         ← RevealInFileManager (open / xdg-open / explorer, sin shell)
│       ├── open_terminal*.go ← OpenTerminal: terminal nativa en una carpeta (Terminal, emulador del escritorio Linux, Windows Terminal / cmd), sin shell
    │       └── documents_<os>.go ← Documentos reales: darwin, linux (XDG), windows (Known Folders), other
    ├── build/                    ← iconos y metadatos de empaquetado por SO
    └── frontend/                 ← Svelte 5 + Vite 8
        ├── index.html
        ├── src/
        │   ├── main.js           ← monta App.svelte
        │   ├── App.svelte        ← shell en CSS Grid: [ActionBar | Sidebar | Workspace], atajo Cmd/Ctrl+B
        │   ├── components/
        │   │   ├── ActionBar.svelte   ← barra vertical de 44 px: Explorador, Guardar, Compilar, Estado del sistema
        │   │   ├── Sidebar.svelte     ← explorador: cajón de 240 px (siempre montado, `inert` si está cerrado)
        │   │   ├── FileTreeItem.svelte ← nodo recursivo del árbol; abre archivos de texto y se pueden arrastrar al editor (panel secundario)
        │   │   ├── Workspace.svelte   ← Editor | Preview (+ CompileLog bajo el editor); solo layout
        │   │   ├── Editor.svelte      ← CodeMirror 6 (tema de tokens, stex) + autoguardado con debounce
        │   │   ├── BottomPanel.svelte ← panel inferior: "Errores LaTeX" | "Terminal CI" | "Terminal", o las dos terminales lado a lado con un divisor (siempre montado)
        │   │   ├── CompileLog.svelte  ← contenido de la pestaña de errores de LaTeX
        │   │   ├── TrustBanner.svelte ← aviso "modo restringido" con un .latexmkrc sin confianza: Confiar y recompilar / Mantener restringido
        │   │   ├── ImportDialog.svelte ← resumen de importación: avisos, nombre, archivo principal, historial git, progreso; Copiar / Abrir en su ubicación
        │   │   ├── Splitter.svelte    ← divisor arrastrable (columnas o filas; ratón, teclado, doble clic)
        │   │   ├── Toast.svelte       ← aviso breve abajo (arrastres rechazados…), nunca modal
        │   │   ├── NoticeList.svelte  ← lista de avisos de Go (info / warning), compartida por el historial de la Terminal CI y la importación
        │   │   ├── TerminalPanel.svelte ← Terminal CI: comandos `ci` (sin escribir `ci`), historial, ↑/↓, Tab, Ctrl+C
        │   │   ├── ShellPanel.svelte  ← pestaña "Terminal": grupos de terminales (hasta 4 lado a lado), lista a la derecha con ✕, +, dividir y "Terminal del sistema"
        │   │   ├── ShellView.svelte   ← un panel de xterm.js para una sesión PTY (fit con debounce, atajos de la app, enlaces que nunca navegan)
        │   │   ├── HealthPanel.svelte ← modal "Estado del sistema" (incluye "Sistema y repositorio")
        │   │   ├── RepositorySetup.svelte ← primer arranque: "Solo para mí" / "Para todos los usuarios"
        │   │   ├── StartScreen.svelte ← cada sesión: Nuevo proyecto, Documento rápido, proyectos, recientes y aviso de documentos rápidos antiguos
        │   │   ├── TabStrip.svelte    ← pestañas de un panel (Multiventana) o cabecera con el nombre del archivo (Minimalista)
        │   │   ├── SearchPanel.svelte ← "Buscar" de la barra lateral (⇧⌘F): resultados por archivo; clic → abre y selecciona la coincidencia
        │   │   ├── PdfContinuous.svelte ← vista continua del PDF (PDFViewer de pdfjs-dist/web): zoom, capa de texto, doble búfer al recargar, SyncTeX
        │   │   └── Preview.svelte     ← PDF.js en <canvas>, doble buffer, conserva la página al recargar
        │   ├── lib/
        │   │   ├── layout.js             ← motor de layout de Multiventana: árbol de divisiones → rectángulos y divisores (funciones puras)
        │   │   ├── panes.svelte.js       ← paneles de editor p1…p4: archivo, pestañas, foco, documento sin título y la distribución global (localStorage)
        │   │   ├── dock.svelte.js        ← arrastrar un panel o la vista previa a otro sitio (zonas: lados o centro = intercambiar)
        │   │   ├── ui.svelte.js          ← estado visual ($state): sidebarOpen, activeTool, healthOpen, splitEditor, focusedPane, startOpen. Nunca va a Go
        │   │   ├── compilation.svelte.js ← reflejo de los eventos compile:* (status, logs, pdfVersion, cached, disparador adaptativo)
        │   │   ├── config.svelte.js      ← reflejo del servicio de configuración (autoCompile) y del evento config:changed
        │   │   ├── workspace.svelte.js   ← reflejo de Go: carpeta, archivo de cada panel, último .tex, archivo principal, árbol, avisos de proyecto grande
        │   │   ├── actions.js            ← acciones globales y runCommand (atajos y menú nativo); registro de los dos paneles del editor
        │   │   ├── languages.js          ← resaltado por tipo de archivo (stex, BibTeX propio, lua, python, shell, yaml)
        │   │   ├── terminal.svelte.js    ← entradas y historial de la Terminal CI (sobreviven al cambio de pestaña)
        │   │   ├── shells.svelte.js      ← sesiones PTY: grupos, foco, apariencia; un solo listener por evento y salida directa a xterm (nunca por $state)
        │   │   ├── synctex.svelte.js     ← SyncTeX: highlight (Editor → PDF) y reveal (PDF → Editor)
        │   │   ├── theme.svelte.js       ← tema claro/oscuro: preferencia system|light|dark en localStorage → <html data-theme>
        │   │   ├── editor-theme.js       ← tema de CodeMirror hecho solo con tokens (EditorView.theme + HighlightStyle)
        │   │   └── pdf.js        ← configuración de PDF.js (worker local) y loadPdf(url)
        │   └── style.css         ← estilos globales mínimos
        └── wailsjs/              ← GENERADO por Wails: no editar a mano
            ├── go/main/App.js    ← bindings de los métodos de App
            ├── go/models.ts      ← tipos TS de los structs de Go (p. ej. system.HealthStatus)
            └── runtime/          ← EventsOn, EventsEmit, etc.
```

**Fuera del repo, en el sistema operativo del usuario (Sección 18):**

```
~/Documents/My-Creative-Ink-Repository/   ← repositorio central = LANZADOR (nunca se abre como proyecto)
├── .creative-ink/                        ← oculta (en Windows con el atributo hidden): datos del editor
│   ├── config.json                       ← valores por defecto del repositorio (servicio de configuración, paso 2)
│   ├── plugins/                          ← plugins del usuario (solo en repositorios personales)
│   └── templates/<Nombre>/               ← plantillas de "Nuevo proyecto" compartidas con el repositorio
├── tmp-Workspaces/                       ← documentos rápidos de un solo archivo
├── plantillas-Memorandum-tex/<id>/        ← maestras del catálogo oficial (nombre reservado: nunca se abren como proyecto; §4.8)
├── plantillas-externas/<fuente>/<id>/     ← maestras de catálogos de terceros (nombre reservado; §4.8)
│   ├── unnamed-tmp1/main.tex             ← uno por subcarpeta: no mezclan auxiliares
│   └── unnamed-tmp2/main.tex
└── Tesis-de-Maestria/                    ← un proyecto = una carpeta (nombre normalizado con "-")
    ├── .creative-ink-meta                ← archivo principal (main.tex)
    ├── main.tex · capitulos/ · figuras/ · referencias.bib
```
- **Convención de nombres:** todo lo que crea el editor usa `-` en lugar de espacios (`My-Creative-Ink-Repository`, `Tesis-de-Maestria`) y sin acentos en las carpetas (`core.Slugify`), para evitar problemas con herramientas que pasan por la shell (minted, externalización de TikZ) y con actualizaciones. El título del documento conserva el nombre original (escapado con `core.EscapeTeX`).
- **Migración:** si `settings.json` apunta a `My Creative Ink Repository`, al arrancar se renombra a `My-Creative-Ink-Repository` (y se actualizan `repositoryPath` y los recientes). Si ya existen las dos carpetas, no se mueve nada y la pantalla de inicio lo avisa.
- **Del usuario, en `<UserConfigDir>/creative-ink/`:** `templates/<Nombre>/` (sus plantillas de proyecto; ante un nombre repetido gana la del repositorio) y `guide/ci-guia.tex` → `.pdf` (la guía que genera `ci guide`).
- **Plantillas de proyecto (§4.6 paso 4):** cada subcarpeta es una plantilla y se copia entera al crear el proyecto (`core.CreateProjectFromTemplate`). No se copian enlaces simbólicos, ocultos (salvo `.creative-ink-meta` y `.latexmkrc`) ni auxiliares, y hay un límite de 2000 archivos y 200 MB. En los archivos de texto, `{{TITULO}}`/`{{TITLE}}` se sustituyen por el nombre del proyecto escapado para LaTeX. El archivo principal sale del `.creative-ink-meta` de la plantilla o, si no hay, de `main.tex` o el primer `.tex`. Un `.latexmkrc` de una plantilla **del usuario** queda **de confianza** (decisión 7); el de una plantilla **del repositorio** llega sin confianza (en un repositorio compartido puede haberlo escrito otra cuenta; Sección 25).
- **Plugins por usuario:** en un repositorio personal, `<repo>/.creative-ink/plugins`; en uno compartido, `<UserConfigDir>/creative-ink/plugins` (nunca donde otras cuentas pueden escribir).
- **Documentos rápidos antiguos:** al empezar cada sesión, la pantalla de inicio lista los que llevan **más de 8 h** sin modificarse (`core.StaleQuickDocs`) y ofrece abrir `tmp-Workspaces` en el Finder. **El editor nunca los borra** (por ahora no hay opción automática).
- **En `settings.json` (por usuario, fuera del repositorio):** la ruta del repositorio, su ámbito, `autoCompile` y los **recientes** (`recentFolders`, 10 como máximo).

| SO | "Solo para mí" (`user`) | "Para todos los usuarios" (`shared`) | Cómo se calcula |
|----|-------------------------|--------------------------------------|-----------------|
| macOS | `~/Documents/My-Creative-Ink-Repository` | `/Users/Shared/My-Creative-Ink-Repository` | Rutas fijas del sistema |
| Linux | `<XDG_DOCUMENTS_DIR>/My-Creative-Ink-Repository` (p. ej. `~/Documentos/…`) | **No disponible** (no hay una carpeta compartida estándar sin `sudo`) | `$XDG_CONFIG_HOME/user-dirs.dirs`; si falta, `~/Documents` |
| Windows | `<FOLDERID_Documents>\My-Creative-Ink-Repository` (puede estar en OneDrive) | `<FOLDERID_PublicDocuments>\My-Creative-Ink-Repository` (normalmente `C:\Users\Public\Documents`) | Known Folders (`golang.org/x/sys/windows`), nunca `%USERPROFILE%` a mano |

- **Avisos del diagnóstico:** en macOS, si Documentos se sincroniza con iCloud; en Windows, si Documentos está en OneDrive (cada compilación subiría `.aux`/`.pdf`). En Linux, cuando la carpeta XDG no es `~/Documents`.
- **Por qué en el primer arranque y no en el instalador:** Wails v2 solo genera instalador en Windows (NSIS); en macOS es un `.app` y en Linux un binario. El primer arranque funciona igual en los tres sistemas.
- **La ruta la decide Go:** el frontend solo envía `"user"` o `"shared"` a `SetupRepository`; los ámbitos desconocidos o no disponibles se rechazan.
- **Creación:** `core.EnsureRepositoryLayout` con `MkdirAll(…, 0755)`: crea `.creative-ink/` y `tmp-Workspaces/`, y **ningún documento en la raíz** (es el lanzador). En modo compartido, la raíz y `tmp-Workspaces` pasan a `0777` + sticky (como `/Users/Shared`: todos pueden crear documentos y solo su dueño puede borrarlos); en Windows mandan las ACL de Documentos públicos. Los archivos nuevos se crean con `O_EXCL`: **nunca sobrescribe**.
- **Elección guardada** por usuario en `<os.UserConfigDir()>/creative-ink/settings.json` (macOS `~/Library/Application Support`, Linux `~/.config`, Windows `%AppData%`). Si el archivo está corrupto, se vuelve a preguntar.
- El usuario puede abrir cualquier otra carpeta con ⌘O; el repositorio central es solo el punto de partida.

## 2. Reglas de capas

```
 Svelte (UI, sin estado crítico)
        │  bindings (request/response)   ▲ eventos (stream/async)
        ▼                                │
 app.go  ── fachada IPC: valida la entrada, delega y traduce errores
        │
        ▼
 internal/core    internal/system      ← sin dependencias de Wails (testeables)
        │                │
        ▼                ▼
   sistema de archivos   subprocesos (latexmk, kpsewhich, gestores de paquetes)
```

- `app.go` es la **única** puerta de entrada desde el frontend. Los métodos públicos de `App` se exponen como bindings.
- `internal/*` **no importa** `github.com/wailsapp/wails`. Para emitir eventos recibe una interfaz o callback inyectado desde `App`.
- El frontend **nunca** toca el disco ni lanza procesos. Todo pasa por Go. La única puerta a comandos arbitrarios es `RunTerminalCommand` (terminal integrada), y solo con lo que el usuario escribe en ella (ver §4.3.4).
- `frontend/wailsjs/` se regenera con `wails dev` o `wails build` (el programador los ejecuta).

## 3. Contrato IPC (vivo: actualizar con cada método o evento nuevo)

| Tipo    | Nombre                | Dirección  | Firma / payload | Sección |
|---------|-----------------------|------------|-----------------|---------|
| Binding | `SystemHealthCheck`   | UI → Go    | `() → system.HealthStatus` = `{ hasPdfLaTeX, hasXeLaTeX, hasLuaLaTeX, hasLatexmk, hasBibTeX, hasBiber, hasKpsewhich: boolean; totalRAMGB, freeDiskSpaceGB: number; cpuCores: number; hardwareTier: string; hardwareTierId: 'basic'\|'advanced'\|'unknown'; repository: system.RepositoryOptions; warnings: string[] }`. Incluye el SO y el repositorio (actual y rutas propuestas) | 2, 9 |
| Binding | `GetWorkspace`        | UI → Go    | `() → main.WorkspaceState` = `{ location, compileTarget, singleFile, needsSetup, needsStart, repositoryPath, canceled, folderPath, filePath, texFilePath, mainFilePath, autoCompile, tree: core.FileNode, truncated, trustStatus, trustFiles }`. **`location`** (Sección 23, §4.7) = `core.ProjectLocation` `{ kind: 'repository'\|'quickdoc'\|'external', folder, gitRoot, syncService, notices: { id, level: 'info'\|'warning', title, text, steps }[] }`: dónde vive la carpeta abierta, calculado por Go al cambiar de carpeta y **antes de abrirla**; incluye `collection` y `documents` (modo colección). **`compileTarget`**: lo que Go compila ahora (principal, o el documento raíz del último `.tex`: en una colección, el `main.tex` del documento que se edita). **`singleFile`**: un archivo suelto abierto en su ubicación (Escritorio, Descargas): el árbol solo lo muestra a él. **`trustStatus`** (`''`\|`trusted`\|`untrusted`\|`restricted`) y **`trustFiles`** describen el `.latexmkrc` de la carpeta donde corre latexmk (Sección 21). `filePath` es el documento activo (cualquier archivo de texto); **`texFilePath`** es el último `.tex` activo: el objetivo de compilación si no hay archivo principal (Sección 19). **`needsStart: true`** con el repositorio listo y sin proyecto abierto: la UI muestra la pantalla de inicio. `autoCompile` es el ajuste de `ci config autocompile` (por defecto `true`). `mainFilePath` es el archivo principal del proyecto (`""` si no hay, o si se borró). Carpeta abierta, documento activo y árbol. **`needsSetup: true`** en el primer arranque, sin crear nada en disco. Desde la Sección 18 **no abre la raíz del repositorio**: sin proyecto, `needsStart: true` | 9, 18 |
| Binding | `GetRepositoryOptions` | UI → Go   | `() → system.RepositoryOptions` = `{ os, osName, user, shared: RepositoryOption; warnings: string[]; currentScope, currentPath }`, con `RepositoryOption` = `{ scope, path, available, reason }`. Rutas propuestas para este SO | 9 |
| Binding | `SetupRepository`     | UI → Go    | `(scope: 'user'\|'shared') → main.WorkspaceState`. Crea el repositorio y su estructura (`.creative-ink/`, `tmp-Workspaces/`) en la ruta que calcula Go y guarda la elección. Devuelve `needsStart` (no abre ninguna carpeta). Rechaza ámbitos desconocidos o no disponibles | 9 |
| Binding | `GetStartScreen`      | UI → Go    | `() → main.StartScreen` = `{ repositoryPath, projects, quickDocs, staleQuickDocs: core.ProjectInfo[]; staleAfterHours; recent: main.RecentFolder[] (= { path, location, gitRoot }, sin las carpetas demasiado amplias, Sección 23); pluginsPath; warnings; templates: core.TemplateInfo[] }` (`TemplateInfo` = `{ name, path, source: 'repository'\|'user' }`), con `ProjectInfo` = `{ name, path, mainFile, modified }` | 18 |
| Binding | `CreateProject`       | UI → Go    | `(name) → main.WorkspaceState`. Crea `<repo>/<Slugify(name)>/` desde la plantilla con `main.tex` como principal, lo abre y lo compila. Error si ya existe o el nombre está reservado | 18 |
| Binding | `CreateQuickDocument` | UI → Go    | `() → main.WorkspaceState`. Crea `tmp-Workspaces/unnamed-tmp<N>/main.tex` (N siguiente libre), lo abre y lo compila | 18 |
| Binding | `OpenProject`         | UI → Go    | `(path) → main.WorkspaceState`. Solo carpetas **dentro del repositorio** (no la raíz, `.creative-ink` ni `tmp-Workspaces`) o **recientes** | 18 |
| Binding | `CreateProjectFromTemplate` | UI → Go | `(name, template) → main.WorkspaceState`. Como `CreateProject`, pero copia la plantilla `template` (su `path`; **solo** las que lista `GetStartScreen`, nunca una carpeta arbitraria). Confía en su `.latexmkrc` **solo si la plantilla es del usuario** (`<UserConfigDir>/creative-ink/templates`); el de una plantilla del repositorio se copia **sin confianza** (Sección 25, §4.8 #1) | 22, 25 |
| Binding | `ListTerminalCommands` | UI → Go   | `() → ci.CommandInfo[]` = `{ name, usage, description, requiresTrust, subcommands: { syntax, description, completion }[] }[]`: el **registro de comandos `ci`** sin manejadores. `completion` es la forma hasta su primer argumento (`compile solo `). La Terminal CI lo usa para Tab; `ci help` y `ci guide` salen del mismo registro | 22 |
| Binding | `OpenSystemTerminal`  | UI → Go    | `() → string`: abre la **terminal del sistema** en la carpeta abierta y devuelve su nombre (`Terminal`, `Konsole`, `Windows Terminal`…). La UI no envía nada: Go elige la carpeta y el emulador, y no ejecuta ningún comando. macOS: `open -a Terminal`; Linux: `$TERMINAL`, el emulador del escritorio (`XDG_CURRENT_DESKTOP`), `x-terminal-emulator` u otro conocido; Windows: `wt.exe -d .` o `cmd.exe` en una consola nueva. Error sin carpeta (`ErrNoFolder`) o sin emulador (`ErrNoTerminal`). Botón "Terminal del sistema" de la pestaña Shell y `ci terminal` | 23 |
| Binding | `InspectDrop`         | UI → Go    | `(id) → core.ImportPreview`: el resumen "¿Qué desea hacer?" de algo arrastrado desde el sistema (mismo análisis y avisos que `InspectImport`). Para un archivo suelto: `file` y `inPlaceSingle` (su carpeta no es de proyecto: abrir en su ubicación abre solo ese archivo); copiarlo (`ImportProject`) lo lleva a un **documento rápido** nuevo | 23 |
| Binding | `OpenBlankDocument`   | UI → Go    | `() → main.WorkspaceState`: ✕ de la pantalla de inicio sin proyecto abierto. Reutiliza el documento rápido más reciente **intacto** (solo `main.tex` con el texto inicial) o crea uno | 23 |
| Evento  | `drop:paths`          | Go → UI    | `main.FileDropEvent` = `{ id, kind: 'open'\|'in-place'\|'choose'\|'rejected', path, name, isDir, extra, message, x, y }`. Go recibe las rutas reales (`runtime.OnFileDrop`, `EnableFileDrop`) y nunca cambia de carpeta solo. `open`: un archivo de texto de la carpeta abierta (`path`, que `OpenFile` vuelve a validar), en el panel bajo el cursor. `in-place`: un proyecto del repositorio o un archivo suyo (sin preguntar). `choose`: fuera del repositorio → `InspectDrop`. `rejected`: `message` (no es texto, carpeta demasiado amplia, importación en curso…). En macOS, los arrastres internos de la página llegan con una ruta vacía y se ignoran | 23 |
| Binding | `InspectImport`       | UI → Go    | `() → core.ImportPreview` = `{ canceled, id, source, proposedName, files, bytes, hasGit, gitRoot, gitFiles, gitBytes, documents, documentCount, collection, mainCandidates, externalRefs: { file, line, ref, exists }[], externalRefCount, notUtf8, symlinks, rcFiles, freeBytes, large, canCopy, copyBlocked, notices }`. Abre el diálogo de carpeta y analiza **sin modificar nada**; Go **se queda la ruta** bajo `id` (la UI nunca la devuelve). Rechaza carpetas demasiado amplias, la que está dentro del repositorio y la que lo contiene. `notices` son los mensajes por defecto (`core.ImportNotices`): el tamaño **siempre**, y fuerte por encima de 2 GB. `canCopy: false` en una colección o sin espacio en disco | 23 |
| Binding | `ImportProject`       | UI → Go    | `({ id, name, mainFile, includeGit }) → void`: **responde al instante** y copia en una goroutine a `<repo>/.creative-ink/importing/<id>/`, que se renombra a `<repo>/<Slugify(name)>/` al terminar (nunca un proyecto a medias). `mainFile` debe ser uno de `mainCandidates`. Error si el análisis ya no existe, el nombre está ocupado (`ErrProjectExists`), no hay espacio o ya hay una importación en curso | 23 |
| Binding | `CancelImport`        | UI → Go    | `() → void`: detiene la copia; se borra lo copiado. También al cerrar la app | 23 |
| Binding | `OpenImportInPlace`   | UI → Go    | `(id) → main.WorkspaceState`: abre la carpeta analizada **en su ubicación**, sin copiar (lo recomendado con git y lo único posible en una colección) | 23 |
| Evento  | `import:progress`     | Go → UI    | `main.ImportProgressEvent` = `{ id, files, bytes, totalFiles, totalBytes }`, como mucho 4 por segundo | 23 |
| Evento  | `import:finished`     | Go → UI    | `main.ImportFinishedEvent` = `{ id, success, canceled, error, folder }`. Con éxito, la UI abre `folder` con `OpenProject` | 23 |
| Binding | `RevealQuickDocuments`| UI → Go    | `() → void`: abre `tmp-Workspaces` en el gestor de archivos (`open` / `xdg-open` / `explorer`, sin shell) | 18 |
| Binding | `MoveEntry`           | UI → Go    | `(from, toDir) → main.MoveResult` = `{ state: WorkspaceState, from, to }`: mueve un archivo o una carpeta del explorador a otra carpeta de la carpeta abierta (arrastrar y soltar). Nunca reemplaza, nunca mete una carpeta en sí misma ni saca nada de la carpeta abierta; actualiza el archivo principal (`.creative-ink-meta`) y el documento activo de Go si estaban dentro de lo movido. La UI guarda antes los cambios pendientes y renombra en su sitio los paneles, pestañas y carpetas expandidas (`remapPath`). Rechazado con un archivo suelto | 24 |
| Binding | `SetActiveDocument`   | UI → Go    | `(path) → main.ActiveDocument` = `{ compileTarget, affectsBuild }`: el usuario enfocó el panel que muestra `path` (un archivo de texto de la carpeta, ya cargado): pasa a ser el documento activo de Go **sin releerlo**. Lo que se compila sigue al **último `.tex` enfocado** (su documento raíz); el ★ sigue mandando. Si el objetivo cambia, se compila (o se muestra el PDF del disco) como al abrir un archivo | 24 |
| Binding | `SearchProject`       | UI → Go    | `(core.SearchQuery = { text, caseSensitive, wholeWord, regex }) → core.SearchResult` = `{ files: { path, rel, matches: { line, column, length, preview, start, end }[] }[], total, truncated }`. Busca en los archivos de texto de la carpeta abierta con los filtros del explorador (sin ocultos, auxiliares ni `node_modules`; UTF-8, hasta 8 MB); solo el archivo suelto en ese modo. Hasta 20 000 archivos y 2000 coincidencias (`truncated`). Una búsqueda nueva cancela la anterior. Regex inválida → `ErrBadPattern` | 24 |
| Binding | `CreateFolder`        | UI → Go    | `(parent, name) → main.WorkspaceState`: "Nueva carpeta" del explorador. `parent` es una carpeta del árbol (se valida dentro de la carpeta abierta); el nombre se normaliza (`Slugify`), sin `/` ni `\`, y nunca reemplaza. Rechazado con un archivo suelto | 24 |
| Binding | `CreateFile`          | UI → Go    | `(parent, name) → main.WorkspaceState`: "Nuevo archivo" del explorador; `.tex` si no lleva extensión, solo archivos de texto, nunca reemplaza (`ErrFileExists`). Pasa a ser el documento activo | 24 |
| Binding | `SaveNewDialog`       | UI → Go    | `(content) → main.WorkspaceState`: guarda el **documento sin título de ⌘N** (solo existía en el editor). Diálogo en la carpeta abierta con `sin-titulo.tex`; el nombre se normaliza con `-` (`Capítulo Dos` → `Capitulo-Dos.tex`); mismas reglas que Guardar como para otras carpetas | 23 |
| Binding | `NewWindow`           | UI → Go    | `() → void`: **⇧⌘N** abre otra ventana **independiente** (otra instancia: `open -n` del `.app` en macOS, el ejecutable en Linux y Windows). En `wails dev` devuelve un error explicativo (la segunda instancia no tendría el servidor de desarrollo): se prueba con `wails build` | 23 |
| Binding | `NewFileDialog`       | UI → Go    | `() → main.WorkspaceState`. Botón **"Nuevo archivo con nombre…"** del explorador (desde la Sección 23, ⌘N abre un documento sin título): diálogo nativo en la carpeta abierta; crea un archivo **vacío** de texto (`.tex` si no lleva extensión) con el nombre normalizado (`core.Slugify`, `Capítulo Dos` → `Capitulo-Dos.tex`) y lo hace documento activo, sin compilar. Debe quedar dentro de la carpeta abierta y **nunca reemplaza** un archivo (`core.ErrFileExists`). `canceled: true` si se cierra. Sin carpeta → `ErrNoFolder` (la UI crea entonces un documento rápido) | 19 |
| Binding | `LoadFile`            | UI → Go    | `(path) → main.OpenedFile`. Lee un archivo de texto de la carpeta para el **segundo panel** del editor; a diferencia de `OpenFile`, **no** cambia el documento activo ni compila | 19 |
| Binding | `RefreshWorkspace`    | UI → Go    | `() → main.WorkspaceState`: vuelve a escanear la carpeta abierta. La UI solo aplica el árbol y el archivo principal (`applyTree`), **nunca** `filePath` | 8, 11 |
| Binding | `OpenFolderDialog`    | UI → Go    | `() → main.WorkspaceState`. Diálogo nativo; `canceled: true` si se cierra. Abre la carpeta y elige `main.tex` o el primer `.tex`. **Rechaza (`core.ErrBroadFolder`) las carpetas que no son un proyecto** (raíz del repositorio, `.creative-ink`, `tmp-Workspaces`, la carpeta personal, Escritorio, Descargas, Documentos, la raíz de un disco) antes de abrir nada; `location` llega ya calculada | 8, 23 |
| Binding | `OpenFile`            | UI → Go    | `(path) → main.OpenedFile` = `{ path, content, compileTarget }` (`compileTarget`: el objetivo tras abrirlo; un capítulo compila su `main.tex`, Sección 23). Cualquier **archivo de texto** dentro de la carpeta abierta (`core.IsEditableFile`: `.tex`, `.bib`, `.sty`, `.cls`, `.txt`, `.md`…). Rechaza los de más de 8 MB y los binarios o no UTF-8 (`core.ErrNotUTF8`: guardarlos los corrompería). Lo hace documento activo y encola la compilación del **objetivo** (un `.bib` conserva el último `.tex`) | 8, 19 |
| Binding | `SaveContent`         | UI → Go    | `(path, content) → main.SaveResult` = `{ saved, affectsBuild }`. **`affectsBuild`** (Sección 24, `core.AffectsBuild`): el archivo puede cambiar el PDF (familia TeX o leído por la última compilación según `<doc>.fls`); la UI solo pide compilar tras guardar uno así (un `README.md` se guarda y nada más; el botón Compilar compila siempre). `OpenFile`/`LoadFile` también lo devuelven. Responde de inmediato y **no compila**: la UI pide `RequestCompile` tras 3 s sin escribir o con Cmd/Ctrl+S. `path` (absoluto, archivo de texto, dentro de la carpeta) viaja con cada guardado. Rechaza la promesa si la ruta no es válida o falla la escritura | 8, 12 |
| Binding | `SaveAsDialog`        | UI → Go    | `(content) → main.WorkspaceState`. Diálogo nativo; si falta la extensión, usa la del documento activo. Solo archivos de texto (`core.ErrNotEditable`). Guarda el **panel principal**. Si el destino está fuera de la carpeta, su directorio pasa a ser la carpeta abierta, **salvo que sea demasiado amplio** (`core.ErrBroadFolder`, comprobado **antes de escribir**). Lo hace documento activo y compila | 8, 23 |
| Binding | `SetMainFile`         | UI → Go    | `(path) → main.WorkspaceState`. `.tex` existente dentro de la carpeta, o `""` para quitarlo. Se rechaza en una **colección** (cada documento compila su `main.tex`; escribiría `.creative-ink-meta` en la raíz del repositorio ajeno) y con un archivo suelto (Sección 23). Se guarda (ruta relativa) en `<carpeta>/.creative-ink-meta` y se recompila el nuevo objetivo | 10 |
| Binding | `RequestCompile`      | UI → Go    | `(trigger: 'auto'\|'manual') → boolean`: encola una compilación del **objetivo** (principal o último `.tex`) sin guardar. **`'auto'`** = temporizador de inactividad del editor: **Go la rechaza si `compile.auto` está apagado** (segundo cerrojo) **o si la carpeta tiene un `.latexmkrc` sin confianza** (Sección 21) **o es un proyecto de una plantilla externa** (§4.8; una manual de ese proyecto termina con `compile:finished` `success: false` sin lanzar latexmk) y el Scheduler la puede **cancelar** si llega otra más nueva (§4.3). **`'manual'`** = ⌘S y los botones Guardar y Compilar: siempre se encola y nunca se cancela. `false` si se rechazó, el trigger es desconocido o la app se está cerrando | 7, 12, 20 |
| Binding | `GetConfig`           | UI → Go    | `() → config.Entry[]` = `{ id, type: 'bool'\|'enum'\|'list'\|'string', default, scopes, description, values?, value, scope }[]`: valor efectivo de cada clave y la capa de la que sale (`default` < `user` < `project`). Incluye `compile.engine` (`enum`: `xelatex` por defecto, `pdflatex`, `lualatex`; capas usuario y proyecto). **`values`** (Sección 25): los valores permitidos de una clave `enum`; una `list` llega como `string[]` (vacía = `[]`, nunca `null`). Un valor guardado inválido (fuera de `values`, de otro tipo o con un elemento inválido) se ignora y manda la capa de abajo | 20, 25 |
| Binding | `SetConfig`           | UI → Go    | `(key, value, scope: 'user'\|'project'\|'') → config.Entry`. Valida clave (id o alias, p. ej. `autocompile`), ámbito y valor; `value: ""` quita el valor de esa capa. Guarda en `settings.json` (usuario) o en `.creative-ink-meta` (proyecto) y emite `config:changed`. Devuelve la entrada efectiva (puede venir de otra capa) | 20 |
| Binding | `ReadTerminalOutput`  | UI → Go    | `(runId, offset) → core.OutputChunk` = `{ runId, data, offset, next, size, done, dropped }`. Hasta 64 KB de la **salida completa** de un comando (en disco), cortados en un límite UTF-8. La UI solo lo llama con "Salida completa" abierta (cada 500 ms mientras el comando sigue). Error si la ejecución ya rotó (se guardan 8) | 20 |
| Binding | `GetProjectHealth`    | UI → Go    | `() → core.ProjectHealth` = `{ folder, warnings: { kind: 'files'\|'size'\|'images', message }[], files, texFiles, largestFile, largestBytes, largestLines, imageCalls, imageBytes, truncated }`: último análisis del detector de proyecto grande (solo informa) | 20 |
| Binding | `SyncTexForward`      | UI → Go    | `(line, file) → main.SyncTexForwardResult` = `{ found, page, x, y, width, height, reason }`. Dónde aparece la línea de `file` (`.tex` del proyecto) en el PDF del objetivo de compilación, en puntos PDF desde la esquina superior izquierda. Sin datos → `found: false` y `reason`, nunca error | 16 |
| Binding | `SyncTexBackward`     | UI → Go    | `(page, x, y) → main.SyncTexBackwardResult` = `{ found, file, line, reason }`. Qué `.tex` del proyecto y qué línea (desde 1) generaron ese punto. Los archivos fuera del proyecto (p. ej. `article.cls`) dan `found: false` | 16 |
| Binding | `RunTerminalCommand`  | UI → Go    | `(cmd) → main.TerminalResult` = `{ command, folder, output, exitCode, timedOut, canceled, durationMs, runId }`. Desde la Sección 20, la **salida completa** se escribe en disco mientras corre (`runId`, `ReadTerminalOutput`) y `output` es solo el resumen (shell: 256 KB como mucho; `ci`: una línea por pasada). **Terminal híbrida:** si la primera palabra es `ci`, la resuelve Go por dentro (§4.3.6, sin shell, sin carpeta obligatoria); si no, ejecuta `cmd` con `sh -c` (macOS/Linux) o `cmd /c` (Windows) en la carpeta abierta, sin stdin, con límite de 30 s y PATH ampliado con TeX y Homebrew. Un código distinto de 0, el timeout o la cancelación son resultados normales; rechaza si no hay carpeta, si el comando está vacío o si ya hay otro en curso. **Ejecución arbitraria por diseño:** solo con texto que escribió el usuario | 15 |
| Binding | `CancelTerminalCommand` | UI → Go  | `() → void`: detiene el comando en curso (mata su grupo de procesos) | 15 |
| Binding | `OpenShellSession`    | UI → Go    | `(cols, rows) → string` (id): abre una **terminal real (PTY)** de la pestaña "Terminal" con la shell de `terminal.shell` o la del sistema (`$SHELL -l`; PowerShell en Windows), en la carpeta abierta (o la carpeta personal). Como mucho **8** a la vez (`ErrTooManySessions`). Ejecución arbitraria por diseño, como `RunTerminalCommand` | PTY |
| Binding | `WriteShell`          | UI → Go    | `(id, data) → void`: lo que el usuario escribió o pegó en esa terminal (`term.onData` de xterm.js), **nunca** texto derivado de documentos, logs o nombres de archivo | PTY |
| Binding | `ResizeShell`         | UI → Go    | `(id, cols, rows) → void`: tamaño nuevo en caracteres (como mucho 1000 × 500). La UI lo llama solo desde `term.onResize`, cuando la rejilla cambia de verdad | PTY |
| Binding | `AckShell`            | UI → Go    | `(id, size) → void`: xterm.js ya procesó `size` bytes de `shell:data`. **Control de flujo:** Go deja de leer la PTY con 256 KB emitidos sin confirmar y sigue al bajar de 64 KB (un `yes` o un `cat` enorme no llena la memoria del WebView) | PTY |
| Binding | `CloseShellSession`   | UI → Go    | `(id) → void`: cuelga la sesión (SIGHUP al grupo de procesos; en Windows, el Job Object). Sin error si ya había terminado | PTY |
| Binding | `GetTerminalAppearance` | UI → Go  | `() → shell.Appearance` = `{ source, profile, fontFamily, fontSize, lineHeight, cursorStyle: 'block'\|'underline'\|'bar', cursorBlink, light, dark: { background, foreground, cursor, selection, ansi: string[16] }, warnings }`: el **perfil por defecto de Terminal.app** (macOS) con `terminal.fontFamily`/`terminal.fontSize` encima; en Linux y Windows, valores por defecto. Nunca falla. La UI lo vuelve a pedir al recuperar el foco la ventana | PTY |
| Evento  | `shell:data`          | Go → UI    | `main.ShellDataEvent` = `{ id, data, size }`: salida de una sesión en lotes (cada 16 ms o 64 KB). `size` son los bytes que la UI confirma con `AckShell` | PTY |
| Evento  | `shell:exit`          | Go → UI    | `main.ShellExitEvent` = `{ id, code }`: la shell terminó. Con código 0 (`exit`, Ctrl+D) la UI cierra el panel; con otro, lo deja visible con el código | PTY |
| Binding | `ConfirmClose`        | UI → Go    | `(saved: boolean) → void`: respuesta a `app:before-close` cuando la UI ya volcó CodeMirror a disco. Si `saved` es `false`, Go pregunta con un diálogo nativo antes de cerrar | 12 |
| Evento  | `compile:started`     | Go → UI    | `main.CompileStartedEvent` = `{ file }`: el **objetivo de compilación** (principal o activo). La UI ignora los eventos de otro objetivo | 8, 10 |
| Evento  | `compile:finished`    | Go → UI    | `main.CompileFinishedEvent` = `{ file, success, logs, durationMs, pdfVersion, pdfModTime, canceled, cached }`. **`canceled`**: una compilación automática obsoleta se canceló y la siguiente ya empezó (la UI sigue en "Compilando…"). **`cached`**: no se compiló nada; es el PDF que ya había en disco, publicado al abrir con `compile.auto` apagado (no cuenta para el disparador adaptativo). `pdfVersion` es la instantánea publicada (0 si falló la compilación o la copia); **si el PDF no cambió** (mismo `ModTime` y tamaño), Go **reutiliza la versión anterior** sin copiarla. `pdfModTime` es el `ModTime` del PDF en ms Unix. No se emite después del cierre | 8, 13, 14 |
| Evento  | `app:before-close`    | Go → UI    | Sin payload. Lo emite `OnBeforeClose` en el primer intento de cerrar la ventana; la UI hace `waitIdle()` y responde con `ConfirmClose`. Go cierra igual a los 2 s si no hay respuesta | 12 |
| Binding | `TrustProject`        | UI → Go    | `() → main.WorkspaceState`. Confía en el `.latexmkrc`/`latexmkrc` de la carpeta donde corre latexmk (la del objetivo de compilación): guarda su SHA-256 en `settings.json`, quita una restricción previa, emite `trust:changed` y **recompila** (manual) con su configuración. Lo usa el botón "Confiar y recompilar"; `ci trust add` hace lo mismo sin recompilar | 21 |
| Binding | `UntrustProject`      | UI → Go    | `() → main.WorkspaceState`. Restringe la carpeta: se olvida el hash y se compila **siempre con `-norc`**, sin volver a preguntar (`restricted`). Emite `trust:changed`. Botón "Mantener restringido" y `ci trust remove` | 21 |
| Evento  | `preview:show`        | Go → UI    | `main.PreviewShowEvent` = `{ file, title, pdfVersion, pdfModTime }`: muestra en la vista previa un PDF que **no** es el objetivo de compilación (la guía de `ci guide`) hasta la siguiente compilación. La UI ofrece "Volver al documento" y desactiva SyncTeX mientras tanto | 22 |
| Evento  | `trust:changed`       | Go → UI    | `main.TrustChangedEvent` = `core.TrustInfo` (`{ folder, status: 'trusted'\|'untrusted'\|'restricted', rcFiles, currentHash, trustedHash }`) + `{ project }`. Al decidir (banner o `ci trust`) o cuando una compilación ve que el `.latexmkrc` cambió (p. ej. tras un `git pull`). La UI lo aplica si `project` es la carpeta abierta | 21 |
| Evento  | `config:changed`      | Go → UI    | `main.ConfigChangedEvent` = `config.Entry` + `{ written, folder }`: una clave cambió (p. ej. `ci config autocompile on`). `value`/`scope` son los efectivos para `folder`; la UI los aplica si es la carpeta abierta | 20 |
| Evento  | `project:health`      | Go → UI    | `core.ProjectHealth` (ver `GetProjectHealth`). Se recalcula con un debounce de 2 s al abrir una carpeta, tras cambios externos y tras guardar; solo se emite si cambió. **Solo avisa:** la UI muestra "⚠ Proyecto grande" con un tooltip y no cambia nada más | 20 |
| Evento  | `terminal:started`    | Go → UI    | `main.TerminalStartedEvent` = `{ runId, command }`: empezó un comando y su salida completa se está guardando en disco | 20 |
| Evento  | `terminal:progress`   | Go → UI    | `main.TerminalProgressEvent` = `{ runId, pass, passes, tool, page, pages, elapsedMs, done, failed }`: progreso de `ci compile`/`ci clean` (pasada, herramienta, última página `[n]` que TeX escribió y total esperado de la compilación anterior), como mucho ~4 por segundo y en cada cambio de pasada | 20 |
| Evento  | `menu:command`        | Go → UI    | `main.MenuCommandEvent` = `{ id }`. Clic en el menú nativo (solo macOS): `new-file`, `new-window`, `new-quick-doc`, `toggle-preview`, `preview-side`, `zoom-in`, `zoom-out`, `zoom-reset`, `search-project`, `mode-pdf`, `mode-minimal`, `mode-multi`, `reset-layout`, `open-folder`, `start`, `save`, `save-as`, `find`, `find-next`, `find-previous`, `select-next`, `goto-line`, `toggle-comment`, `toggle-sidebar`, `toggle-terminal`, `split-editor`. La UI lo ejecuta con `runCommand`, igual que los atajos | 19 |
| Evento  | `workspace:changed`   | Go → UI    | `main.WorkspaceChangedEvent` = `{ folder }`. Se crearon, borraron o renombraron archivos o carpetas fuera de la app (con debounce de 300 ms y **solo si el árbol visible cambió**). La UI llama a `RefreshWorkspace` si `folder` sigue abierta | 11 |
| HTTP    | `/__preview/document.pdf?v=<pdfVersion>` | WebView → Go | `GET` → instantánea **inmutable** del PDF del objetivo de compilación (`core.PDFSnapshots`; se guardan las 3 últimas). Admite `Range` → **206 Partial Content** (`http.ServeContent`: `Accept-Ranges`, `Content-Length`, `Content-Range`). Sin `v`, sirve la más reciente; una versión desconocida da 404 | 4, 13 |

## 4. Motores LaTeX (requisito de producto)
- **Detección (`internal/system/health.go`):** primero `exec.LookPath` y, si falla, `fallbackDirs` (`/Library/TeX/texbin`, `/opt/homebrew/bin`, `/usr/local/bin`, `/usr/bin`) más `/usr/local/texlive/*/bin/*`. Motivo: en macOS, una app abierta desde el Finder o el Dock **no hereda el PATH de la shell**.
- El runner base es `latexmk`, con el motor como flag: `-pdf` (pdflatex), `-xelatex`, `-lualatex`.
- `internal/system` detecta en `PATH`, y en rutas típicas (`/Library/TeX/texbin`, `/usr/bin`, `/usr/local/texlive/*/bin/*`), qué hay instalado.
- La instalación de lo que falte (MacTeX/BasicTeX y `tlmgr` en macOS; `apt`/`dnf`/`pacman` en Linux) se **propone** al usuario y él la confirma.

## 4.1 Perfil de hardware (Módulo 1, parte 2)
- `internal/system/health.go` usa `runtime.NumCPU()`, `gopsutil/v3/mem` (RAM total, en GB binarios) y `gopsutil/v3/disk` (espacio libre en `/`, en GB decimales como Finder).
- **Tier:** si la RAM es menor a 8 GB → `basic` (solo API en la nube); si es de 8 GB o más → `advanced` (IA local tipo Ollama); si no se pudo leer → `unknown`.
- **Errores:** cada medición es independiente. Si una falla, su campo queda en 0 y se agrega un mensaje en `warnings`; el binding nunca rechaza la promesa por una lectura de hardware.

## 4.2 Editor y autoguardado (Módulos 2 y 4)
- **CodeMirror 6** con un setup mínimo hecho a mano (sin `basicSetup`): números de línea, historial, `defaultKeymap`, `indentWithTab`, `bracketMatching`, resaltado según el archivo (`lib/languages.js`) y el tema de tokens de `lib/editor-theme.js` (claro y oscuro con las mismas variables CSS; ver la skill `ui-svelte-architect`, A2–A3).
- **Archivos de texto (Sección 19):** se abren y editan `.tex`, `.bib`, `.sty`, `.cls`, `.bst`, `.txt`, `.md`, `.csv`, `.json`, `.yaml`, `.lua`, `.py`, `.sh`, `Makefile`… (`core.IsEditableFile`); el resto sale atenuado en el explorador. Los auxiliares (`.aux`, `.log`…) siguen ocultos. Go rechaza archivos de más de 8 MB, binarios o **no UTF-8** (un `.bib` antiguo en Latin-1 se corrompería al autoguardar: hay que convertirlo antes). Resaltado: `stex` para la familia TeX, un modo **BibTeX** propio, y `lua`/`python`/`shell`/`yaml` de `legacy-modes`; el resto, texto plano.
  - **Objetivo de compilación:** el archivo principal (★) o, si no hay, el **último `.tex`** abierto en el panel principal (`App.texDoc` / `WorkspaceState.texFilePath`). Abrir `referencias.bib` no cambia la vista previa, y guardarlo recompila el documento. Un `.bib` nunca es principal ni usa SyncTeX.
- **Comandos de edición (todos de CodeMirror, `@codemirror/search` + `@codemirror/commands`):** deshacer/rehacer (⌘Z, ⇧⌘Z), **buscar y reemplazar** (⌘F; panel arriba, en español), siguiente/anterior (⌘G, ⇧⌘G), **ir a la línea** (⌥⌘G), siguiente coincidencia (⌘D), resaltar las demás apariciones de la selección, **varios cursores** (⌥-clic) y selección en columna (⇧⌥-arrastrar), comentar/descomentar con `%` (⌘/), mover y copiar líneas (⌥↑/↓, ⇧⌥↑/↓), borrar línea (⇧⌘K), sangrar (⌘] / ⌘[ y Tab). ⌘-clic sigue siendo SyncTeX en los `.tex`. En Linux y Windows, ⌘ = Ctrl y ⌥ = Alt.
- **Atajos de la app** (`App.svelte` → `runCommand` en `actions.js`): **⌘N documento sin título** en esta ventana (se escribe al instante; ⌘S lo guarda con el diálogo en la carpeta del proyecto; sin proyecto, documento rápido), **⇧⌘N nueva ventana** (otro proceso, independiente), **⌥⌘N documento rápido** (Sección 23, como VS Code), **⌥⌘P mostrar u ocultar la vista previa**, **⌘+ / ⌘- / ⌘0 zoom** del texto de la interfaz y del editor (Sección 24), ⌘O abrir carpeta, ⌘S guardar y compilar, ⇧⌘S guardar como, ⌘B explorador, ⌘J / Ctrl+` terminal, ⌘\ dividir el editor.
- **Menú nativo (`menu.go`, solo macOS):** Archivo, Edición (rol nativo de Wails: deshacer, cortar, **copiar, pegar**, seleccionar todo), Buscar, Ver y Ventana. **Sin él, ⌘C/⌘X/⌘V no funcionan en WKWebView** (Wails no crea ningún menú si `options.App.Menu` es nil). Los clics emiten `menu:command` y la UI ejecuta el mismo `runCommand` que los atajos. Los aceleradores del menú no duplican los atajos: WKWebView entrega cada tecla primero a la página y solo pasa al menú las que nadie atendió (`preventDefault`). En Linux y Windows no hay menú (sería una barra dentro de la ventana) y los WebViews ya gestionan el portapapeles. Las etiquetas del menú Edición las pone Wails (no se pueden traducir).
- **Editor dividido (⌘\, botón en la ActionBar, menú Ver):** un segundo panel junto al principal para ver dos archivos lado a lado (por ejemplo, un capítulo y `referencias.bib`); el editor ocupa 2/3 del ancho y la vista previa 1/3. El panel principal es el documento activo de Go (`OpenFile`: decide qué se compila; Guardar como actúa sobre él); el segundo solo lee y guarda en su sitio (`LoadFile` + `SaveContent`). El explorador abre en el panel con el foco (marcado con una línea de acento). **Un mismo archivo nunca está en los dos paneles** (sus autoguardados se pisarían): elegirlo enfoca el panel que ya lo tiene. Guardar con ⌘S, cambiar de carpeta y cerrar la app vuelcan los dos paneles; cerrar la división guarda antes el segundo. **Arrastrar y soltar (2026-11-09):** un archivo editable arrastrado desde el explorador y soltado sobre el área del editor se abre en el **panel secundario** (activa la división si hacía falta; `openInSecondaryPane` en `actions.js`, que solo acepta archivos editables del árbol). Si ya está en un panel, se enfoca allí. Los manejadores van en fase de captura (`Workspace.svelte`) para que CodeMirror no inserte la ruta como texto; un tipo MIME propio (`application/x-creative-ink-path`) distingue estos arrastres de los de texto. **Divisor arrastrable (2026-11-09):** una barra de 4 px entre los dos paneles (`cursor: col-resize`) ajusta `ui.splitRatio` (20–80 %) al arrastrar. También responde a ←/→ con el foco y a doble clic, que centra la división. La proporción se recuerda entre sesiones en `localStorage`, porque es puramente visual.
- **Dos debounces** que cada tecla reinicia (Sección 12):
  - **1 s → guardar** (`SAVE_DELAY_MS`): el documento se convierte en texto **una sola vez** y se envía con `SaveContent`. Nunca hay más de un guardado en curso; los que llegan mientras tanto se juntan en uno con el contenido más reciente.
  - **Compilar tras la inactividad** (adaptativo, 3 s como mínimo, §4.5): **solo si `compile.auto` está activado** (por defecto no, Sección 20). `saveAndCompile()` espera a que el guardado llegue a disco y llama a `RequestCompile('auto')`. Mientras se escribe de corrido, latexmk no se ejecuta.
- **Cmd+S (macOS) / Ctrl+S (Linux y Windows) ya está soportado:** listener global en `App.svelte` con `preventDefault()`. Guarda al instante, sin esperar los debounces, y luego compila. También funciona dentro de CodeMirror (su `keydown` llega a `window`; se quitó el `Mod-s` del keymap del editor para que no haya dos manejadores). Los botones Guardar y Compilar hacen lo mismo. Si el guardado falla, no se compila.
- **Seguridad de datos:** si falla `OpenFile` (o `LoadFile` en el segundo panel), el editor no cambia de archivo y queda de solo lectura hasta abrir otro, así el autoguardado nunca sobrescribe un archivo con un documento vacío.
- **Cierre seguro (`OnBeforeClose`, Sección 12):** protocolo en dos fases sin bloquear (en Windows el hook corre en el hilo de la UI, y `runtime.Quit` vuelve a llamarlo en los tres sistemas):
  1. Primer cierre → `App.beforeClose` lo **previene**, emite `app:before-close` y arma un temporizador de 2 s (`closeFlushTimeout`).
  2. La UI hace `waitIdle()` (vuelca CodeMirror a disco) → `ConfirmClose(saved)` → `closeAllowed` → `runtime.Quit` → `beforeClose` ahora permite cerrar.
  3. Sin respuesta en 2 s, Go cierra igual. Con `saved = false`, un diálogo nativo pregunta "Cerrar sin guardar" / "Cancelar".
  - Un segundo clic en ✕ mientras se vuelca se ignora. `quit` y `confirmQuit` se inyectan para los tests.

## 4.3 Pipeline de compilación (Módulo 3)
- `internal/compiler.CompileLaTeXContext(ctx, workdir, filename)` ejecuta `latexmk <motor> -interaction=nonstopmode -halt-on-error -synctex=1 <filename>` (sin shell), donde `compile.engine` elige `-pdf` (`pdflatex`), `-xelatex` (por defecto) o `-lualatex`. `-synctex=1` (desde la Sección 16) escribe `<doc>.synctex.gz` para SyncTeX. `CompileLaTeX` es el mismo sin cancelación externa. **Con un `.latexmkrc` sin confianza (Sección 21)** añade delante `-norc` y `-r <rc del usuario>` (`~/.latexmkrc`, `$XDG_CONFIG_HOME/latexmk/latexmkrc`): las opciones llegan en el `context` (`compiler.WithCompileOptions`), así que ni el Scheduler ni `CompileFunc` cambian de firma.
  - **Resolución de binarios:** `system.FindBinary` comprueba primero el motor elegido y después encuentra latexmk; si el motor falta, `compile:finished` lo informa sin lanzar latexmk. El directorio de latexmk se antepone al `PATH` del subproceso para que encuentre el motor y biber aunque la app se abra desde el Finder. Un motor desconocido es un error y nunca se convierte en un argumento.
  - **Proyectos de una plantilla del catálogo (`ProjectMeta.Template`, §4.8):** `compileOptionsFor(dir)` añade `-no-shell-escape` (después del motor) si la carpeta abierta o la del objetivo tienen origen de catálogo. Si el origen es `external` (o un `kind` desconocido: falla cerrado), el Scheduler **no lanza latexmk**: emite `compile:started` y `compile:finished` con `success: false` y el log "Las plantillas externas solo se compilan desde la Terminal CI: `ci compile rapido`"; `RequestCompile('auto')` devuelve `false` y al abrir no se compila.
  - **Seguridad:** el nombre de archivo no puede tener directorios ni empezar con `-`. Las ejecuciones van en serie (mutex) y tienen un límite de 60 s.
  - **Logs:** stdout y stderr van al mismo buffer. Si falla, los bloques `! ...` hasta `l.<n>` (más su línea de continuación) salen primero de `<doc>.log` y, si el `.log` no tiene errores, de stdout. Después va la cola de la salida (máximo 32 KB). Un bloque sin `l.<n>` se corta a las 6 líneas o en el siguiente `! `.
- **Flujo asíncrono:** autoguardado → `SaveContent` → responde `{saved}` (no compila). Compilar es otra petición: `RequestCompile('auto'|'manual')` → `Scheduler.Request(trigger)` → goroutine: `compile:started` → `CompileLaTeXContext` → `compile:finished` → `compilation.svelte.js` actualiza `pdfVersion` → `Preview` recarga el canvas.
  - **Scheduler:** un solo worker. Si llegan peticiones mientras compila, se juntan en **una** compilación más, que lee el archivo más reciente del disco: tres guardados rápidos producen como mucho dos compilaciones. Un `panic` se recupera y se informa como fallo. Al cerrar la app, `OnShutdown` → `Close(3s)` cancela latexmk y descarta lo pendiente.
  - **Cancelación acotada (Sección 20):** cada compilación tiene su propio contexto y su *trigger* (`auto`/`manual`). Una petición nueva **cancela la compilación automática en curso** si todavía es joven (menos de la mitad de lo que tardó la última, o 5 s antes de la primera) y la siguiente empieza en cuanto latexmk muere. Límites contra la inanición: **nunca** se cancela una manual (⌘S), y la que sigue a una cancelada **no se puede cancelar** (nunca dos veces seguidas). La cancelada emite `compile:finished` con `canceled: true` y no publica PDF. *Riesgo conocido:* un `.aux` a medias puede costar una pasada extra; latexmk suele recuperarse solo.
  - **Árbol de procesos:** latexmk y las herramientas de `ci` se lanzan con `system.KillTreeOnCancel`. En macOS/Linux van en su propio grupo de procesos (`Setpgid`) y cancelar hace `kill(-pid)`; en Windows, `taskkill /T /F` (y sin ventana de consola). Antes, cancelar mataba latexmk pero dejaba **xelatex/biber huérfanos** escribiendo el mismo `.aux`.
  - Los eventos se emiten por `App.emit`, inyectable: `runtime.EventsEmit` hace `log.Fatalf` si el contexto es `nil`, así que los tests nunca lo llaman.
- **Visor PDF:** PDF.js (`pdfjs-dist` 6.5) en `<canvas>`, igual en macOS y Linux (se descartó el iframe porque WebKitGTK no muestra PDFs).
  - **Worker local** con `pdf.worker.min.mjs?url`, que Vite empaqueta como asset; Wails lo sirve con MIME `text/javascript`. Funciona sin conexión.
  - **Carga por rangos (Sección 13, sustituye a la carga completa):** `loadPdf(url)` → `getDocument({ url, rangeChunkSize: 65536, disableAutoFetch: true, disableStream: true, worker })`. PDF.js descarga solo los bloques de la página que dibuja.
    - `disableAutoFetch` **solo funciona con `disableStream: true`** (documentación de pdfjs-dist 6); con `disableStream: false` se descargaría el archivo entero por streaming.
    - **Transporte (verificado en el código):** en macOS y Linux la app corre en `wails://`, que no es http(s), así que PDF.js usa XMLHttpRequest (`PDFNetworkStream`); en Windows (`http://wails.localhost`) usa `fetch`. El puente de Wails reenvía `Range` y devuelve `206` en macOS (`NSHTTPURLResponse`), en Windows (WebView2) y en Linux con WebKitGTK ≥ 2.36 (tag `webkit2_41`). **En Linux sin tags (`webkit2_legacy`) no pasan cabeceras:** PDF.js no ve `Accept-Ranges` y descarga el archivo entero, sin errores.
    - **Instantáneas inmutables:** al cargar por rangos, PDF.js lee trozos *después* de abrir el documento, y latexmk reescribe `<doc>.pdf` en el mismo archivo en la siguiente compilación (se mezclarían bytes de dos versiones). Al terminar con éxito, el worker copia el PDF en streaming (sin RAM extra) a `core.PDFSnapshots` (carpeta temporal privada, 3 versiones, se borra al cerrar). La copia ocurre en la misma goroutine que latexmk, así que nunca coincide con una compilación. `compile:finished` lleva `pdfVersion` y la UI carga `?v=<pdfVersion>`.
  - **Recarga:** `pdfVersion` cambia → `$effect` → `reload()`. Cada carga recibe un número de secuencia y las viejas se descartan. La página se dibuja en un canvas fuera de pantalla y se copia al visible de una vez (sin parpadeo). Si algo falla, el canvas conserva el último PDF válido.
  - Al redimensionar el panel, `ResizeObserver` vuelve a dibujar con un debounce de 150 ms. Se tiene en cuenta `devicePixelRatio` para pantallas Retina.
  - **Ciclo de vida (pdfjs-dist 6, verificado en el código fuente):**
    - `PDFDocumentProxy` **no tiene `destroy()`** en la v6. Un documento se libera con `doc.loadingTask.destroy()` (es asíncrono); `releasePdf()` lo envuelve sin lanzar errores.
    - **Un solo `PDFWorker` compartido**, que se pasa en `getDocument({ worker })`. Sin él, cada `getDocument` crea su propio Web Worker. Con él, `loadingTask.destroy()` libera el documento (páginas, fuentes y estado en el worker) pero conserva el hilo.
    - **Renderer worker (Sección 20):** `GlobalWorkerOptions.rendererSrc = pdf.renderer.min.mjs?url`. PDF.js 6.5 pinta la página en un `OffscreenCanvas` dentro de su propio Web Worker y el hilo principal solo copia el `ImageBitmap` terminado (`drawImage`), así que las imágenes pesadas y las figuras TikZ **ya no bloquean CodeMirror**. Es **un worker por documento** y lo termina `loadingTask.destroy()` (`releasePdf`). El doble buffer de `Preview.svelte` no cambia. Si falta `OffscreenCanvas` 2D (WebKitGTK antiguo), PDF.js vuelve solo al hilo principal, sin errores.
    - **Propiedad:** solo existe un documento vivo (`pdfDoc`). Uno nuevo se promueve (y se libera el anterior) o se libera en el `finally`, sin excepción.
    - Antes de liberar un documento, se cancela su render (`renderTask.cancel()`), como exige PDF.js.
  - **Retención de página:** `currentPageNumber` (por defecto 1) se conserva entre compilaciones y se ajusta a `numPages` si el PDF nuevo tiene menos páginas.
  - **Navegación (2026-11-09):** el encabezado tiene "‹ Página X de Y ›". Los botones cambian `currentPageNumber` y vuelven a dibujar con PDF.js; si hay una recarga en curso, solo mueven la página y es la recarga la que la dibuja.
  - **Si WebKitGTK antiguo falla con la build moderna:** usar `pdfjs-dist/legacy/build/pdf.mjs`.
- **Test de integración opcional:** `CREATIVE_INK_LATEX_TEST=1 go test ./internal/compiler -run Integration -v` (lo ejecuta el programador).

## 4.3.1 Carpetas, archivos y explorador (Sección 8)
- **Rutas absolutas en el puente.** Go valida cada una con `core.ResolveInFolder`: dentro de la carpeta abierta y siguiendo symlinks, para que un enlace no pueda escapar. Así, un guardado tardío de una carpeta anterior se **rechaza** en lugar de escribirse en la nueva.
- **Estado en Go:** `App.folder` y `App.docPath` protegidos por `sync.RWMutex`. El compilador toma el documento activo al **empezar** cada compilación (`compilingDoc`, solo en la goroutine del worker) y los eventos llevan ese `file`.
- **Cambio de archivo en el frontend:** cambia `workspace.currentFilePath` → `$effect` en `Editor` → editor de solo lectura → `waitIdle()` (guarda lo pendiente en el archivo **anterior**) → `OpenFile` → `view.setState()`. `setState` no dispara los update listeners (sin autoguardado) y empieza un historial de deshacer nuevo. Si no se pudo guardar, **no cambia de archivo**.
- **Abrir carpeta y Guardar como** también llaman antes a `waitIdle()`. Guardar como usa `adopt(path)`: mismo texto, archivo nuevo, sin recargar (se conservan cursor e historial).
- **Diálogos inyectables** (`pickFolder`, `pickSavePath`), igual que `emit`, para testear sin el runtime de Wails.
- **Decisión de diseño:** un solo archivo activo a la vez, sin pestañas.

## 4.3.2 Proyectos de varios archivos: archivo principal (Sección 10)
- **Objetivo de compilación** = archivo principal si el proyecto tiene uno **y existe en disco**; si no, el documento activo. `App.compileTarget()` lo decide para el Scheduler (`compilingDoc` se toma al empezar cada compilación), para `preview.go` (qué PDF se sirve) y para el `file` de los eventos.
- **Persistencia:** `<carpeta>/.creative-ink-meta` (JSON: `{ version, mainFile }`), con `mainFile` **relativo y con `/`**, así el proyecto se puede mover o compartir entre sistemas. Es un archivo oculto, así que no aparece en el explorador. Se recarga cada vez que cambia la carpeta abierta. Si es inválido (fuera de la carpeta, no `.tex`, borrado), se ignora y se compila el activo.
- **Guardar cualquier `.tex`** de la carpeta recompila el principal (el Scheduler junta las ráfagas).
- **Frontend:** `compileTarget()` en `workspace.svelte.js` (`mainFilePath || currentFilePath`) es la clave del `Preview` y el filtro de los eventos `compile:*`. Al saltar entre capítulos, el objetivo no cambia: el PDF, la página y el log se conservan.
- **UI:** insignia `★ MAIN` en el árbol. Al pasar el ratón por un `.tex` aparece ☆ ("Establecer como principal"); en el principal, ★ lo quita. La vista previa muestra qué PDF se ve (`· main.pdf`).

## 4.3.3 Explorador reactivo a cambios externos (Sección 11)
- **`core.FolderWatcher`** (`fsnotify` v1.9, sin Wails) vigila la carpeta abierta y sus subcarpetas con los mismos filtros que `ScanTree` (`isIgnoredEntry`). `fsnotify` no es recursivo: las carpetas nuevas se añaden al vuelo.
- **Solo cambios de estructura:** `Create`, `Remove` y `Rename`. Se ignoran las escrituras (autoguardado, latexmk), los auxiliares de LaTeX, el `.tmp` del guardado atómico y los archivos ocultos (`.creative-ink-meta`).
- **Debounce de 300 ms** (`WatchDebounce`) en la goroutine del watcher, que además recupera los panics. Si hay *overflow* de eventos, se refresca igualmente.
- **Sin eventos falsos:** `App.onFolderChanged` vuelve a escanear y compara `core.TreeSignature` con la anterior. Solo emite `workspace:changed` si el árbol visible cambió (kqueue informa `Remove`+`Create` cuando el guardado atómico reemplaza `main.tex`).
- **Ciclo de vida:** `App.restartWatcher()` al cambiar de carpeta (vigila siempre la carpeta *actual*, aunque dos cambios coincidan), `stopWatching()` en `OnShutdown`. Los callbacks de un watcher viejo se descartan. En los tests, `watchFolder` se inyecta.
- **Límites:** como mucho 256 carpetas vigiladas (`maxWatchedDirs`) y 6 niveles. En macOS, kqueue abre un descriptor por carpeta **y por archivo** vigilado; Go ≥ 1.19 sube el límite blando de descriptores al duro al arrancar.
- **Frontend:** `listenWorkspaceEvents()` (en `actions.js`, se da de baja en `onDestroy`) → `refreshWorkspace()`, con un solo refresco en curso y los demás juntados en uno. `applyTree()` no cambia el archivo abierto: un refresco durante un cambio de archivo no puede devolver el editor al archivo anterior.

## 4.3.4 Terminal integrada (Sección 15)
- **Backend:** `core.ExecuteCommand(cmd, workdir)` / `ExecuteCommandContext(ctx, …, extraEnv)`:
  - **`sh -c` en macOS/Linux y `cmd /c` en Windows.** Es la **única excepción** a la regla de "nunca usar un shell" de la skill `latex-toolchain-orchestrator`: una terminal existe precisamente para ejecutar lo que escribe el usuario. latexmk y cualquier otro proceso interno siguen sin shell.
  - Límite de **30 s**; un timeout o una cancelación matan el **grupo de procesos** entero (`Setpgid` + `kill(-pid)`), no solo el `sh`. En Windows, `cmd.exe` se lanza sin ventana (`CREATE_NO_WINDOW`) y con la línea de órdenes sin reescapar (`CmdLine`): **`cmd.exe /d /s /c "<comando>"`** (2026-11-10). Con `/s`, `cmd` solo quita el par de comillas exterior, así que un comando que empieza con comillas y tiene más de dos (`"C:\Program Files\…\git.exe" log "--format=%h %s"`) llega intacto; `/d` ignora los AutoRun del registro. *Límites conocidos en Windows:* los nietos pueden sobrevivir a la cancelación (haría falta un Job Object), y la salida de `cmd` llega en la página de códigos de la consola, no en UTF-8 (acentos sin verificar).
  - **Intérprete:** `/bin/sh` (en Debian/Ubuntu es `dash`) y `cmd.exe`, no la shell del usuario: no hay alias ni PATH de `.zshrc`/`.bashrc`, ni PowerShell.
  - **No interactivo:** sin stdin (EOF inmediato), `TERM=dumb`, `NO_COLOR`, `PAGER`/`GIT_PAGER=cat`, `GIT_TERMINAL_PROMPT=0` y `GIT_EDITOR=true` (un `git commit` sin `-m` se aborta en lugar de quedarse esperando). `sudo` y los editores no funcionan.
  - **PATH:** `system.ToolPATH()` añade al final las rutas de TeX y Homebrew que faltan (una app abierta desde el Finder no las tiene), así `tlmgr` y `git` de Homebrew se encuentran.
  - Salida combinada (stdout+stderr) limitada a **256 KB**, con un aviso de truncado.
- **Fachada:** `RunTerminalCommand` ejecuta en la carpeta abierta, **un comando a la vez** (`termMu`), y devuelve `TerminalResult`. `CancelTerminalCommand` lo detiene; `OnShutdown` también. El binding puede tardar hasta 30 s: no bloquea otros bindings (Wails atiende cada llamada en su propia goroutine), y la UI muestra "Ejecutando…".
- **Frontend (desde la terminal PTY, 2026-12-15):** `BottomPanel.svelte` bajo el editor, con pestañas **"Errores LaTeX" | "Terminal CI" | "Terminal"**, siempre montado. La antigua pestaña "Shell" (`sh -c` por línea) **se sustituyó** por la terminal real de "Terminal PTY" (abajo): la UI ya no envía a `RunTerminalCommand` nada que no empiece por `ci` (sigue aceptándolo en Go, pero ninguna vía de la UI lo usa). El botón ⊟ de la barra de pestañas muestra **la Terminal CI a la izquierda y la Terminal a la derecha**, con un divisor (`ui.bottomSideBySide`, `ui.bottomSplitRatio`, en `localStorage`); las dos viven en un mismo contenedor y solo cambian de rectángulo, así que ni xterm ni el historial de la CI se vuelven a montar. Ctrl+` / ⌘J y el botón de la ActionBar (`toggleTerminals`) abren la última terminal usada o cierran el panel si ya se ve una. Descripción anterior (Terminal CI | Shell), para referencia:
  - **Terminal CI:** prompt `CI ❯` en el color de acento. Se escribe **sin `ci`**: `compile completo` se envía como `ci compile completo` (`toCiCommand`; si el usuario escribe `ci`, no se duplica). La sugerencia en gris sale de `CI_COMMANDS` y se acepta con Tab o →. Funciona sin carpeta abierta.
  - **Shell:** prompt `$` neutro tras la carpeta. La línea se envía **tal cual** a `RunTerminalCommand` y necesita una carpeta. Un error de compilación lo abre en su pestaña solo si estaba cerrado (si no, un punto rojo en la pestaña), y lo cierra al compilar bien si lo había abierto él. `TerminalPanel.svelte`: Enter ejecuta, ↑/↓ recorre el historial, Ctrl+C o "Detener" cancela, `clear`/`cls` limpia la vista. Atajos: **Ctrl+`** o **⌘J / Ctrl+J**, y botón en la ActionBar.
- **Seguridad:** `RunTerminalCommand` es **ejecución arbitraria de comandos por diseño**. Si alguna vez se ejecutara JavaScript ajeno en el WebView (por ejemplo, por una vulnerabilidad de PDF.js con un PDF malicioso), podría usarla. Reglas: la UI **solo** le pasa lo que el usuario escribió en la terminal, **nunca** texto derivado de documentos, logs o nombres de archivo; mantener `pdfjs-dist` actualizado; y no renderizar HTML que no sea nuestro (`{@html}` está prohibido con contenido externo).
- **Salida completa en disco (Sección 20):** cada comando se guarda mientras corre (`core.OutputSpool`, `ExecuteCommandStream`) y "Salida completa" la lee con `ReadTerminalOutput` (ver §4.3.6).
- **Terminal del sistema (2026-11-10):** para lo que esta terminal no puede hacer (`sudo`, comandos interactivos, la shell del usuario con sus alias), el botón **"Terminal del sistema"** de la pestaña Shell y `ci terminal` abren la terminal nativa en la carpeta del proyecto (`OpenSystemTerminal` → `system.OpenTerminal`). Go elige la carpeta y el emulador; la UI no envía ningún texto, así que no amplía la superficie de `RunTerminalCommand`. En Linux, el emulador se elige con `$TERMINAL` → el del escritorio → `x-terminal-emulator` → el primero conocido instalado, y se separa de la sesión de la app (`Setsid`). En Windows se pasa `-d .` a `wt.exe` con la carpeta como directorio de trabajo, porque `wt` trata `;` como separador de comandos.
- **Pendiente:** elegir la terminal externa preferida (iTerm, WezTerm…) con una clave `terminal.external`; la página de códigos de `cmd.exe` deja de importar en la pestaña Terminal (ConPTY), pero sigue en `RunTerminalCommand`.

### Terminal real (PTY) — pestaña "Terminal" (2026-12-15, `edbf972` y `f644922`; probada por el usuario e integrada en `DEV`)
Sustituye a la pestaña "Shell": una terminal como la de VS Code, con la shell del usuario, sus alias y su prompt, TTY real (`sudo`, `vim`, `git commit` sin `-m`, `ssh` con frase de paso) y sin límite de 30 s. **La Terminal CI no cambia.**
- **Backend (`internal/shell`, fachada `shell_app.go`):** `creack/pty` en macOS/Linux (sesión y grupo propios; cerrar = SIGHUP al grupo) y **ConPTY + Job Object** en Windows (cerrar mata a todos los nietos: resuelve la deuda de Job Objects para esta terminal). Shell: `terminal.shell` (ruta absoluta, solo capa del usuario; un valor erróneo se informa, nunca se sustituye) o la del sistema (`$SHELL -l`; PowerShell `-NoLogo` en Windows). Entorno real (sin `TERM=dumb`, `NO_COLOR` ni pagers desactivados) con el PATH ampliado (`system.ToolPATH()`). Hasta 8 sesiones; salida en lotes de 16 ms o 64 KB; control de flujo con `AckShell` (256 KB / 64 KB). `OnShutdown` cierra todas.
- **Apariencia:** `GetTerminalAppearance` lee el perfil por defecto de Terminal.app (`com.apple.Terminal.plist`, fuente de `NSFont` archivado, colores ANSI, cursor); `terminal.fontFamily` y `terminal.fontSize` (8–40) lo sustituyen. El perfil "Basic" sigue al tema claro/oscuro de la app; uno con colores propios usa los suyos en los dos. El panel se pinta con el fondo del perfil (datos de Go, no un token: la terminal es del usuario, como la hoja del PDF es del documento).
- **UI (`ShellPanel.svelte`, `ShellView.svelte`, `lib/shells.svelte.js`), como VS Code:** grupos de terminales; uno visible a la vez, y cada grupo con hasta **4 paneles lado a lado** con divisores. A la derecha, la lista de grupos (✕ al pasar el ratón), **+** (nueva), **dividir** y **"Terminal del sistema"**. La primera terminal se abre sola al mostrar la pestaña vacía.
- **Cuellos de botella (reglas):** un solo listener por evento (`shell:data`, `shell:exit`) para todas las sesiones, despachado por id con un `Map`; la salida **nunca pasa por `$state`** (va directa a `term.write` y se confirma en su callback); la salida que llega antes de montar la vista se guarda (acotada por el control de flujo); todo panel sigue montado (CSS, nunca `{#if}`) y un panel oculto no hace fit ni dibuja; fit con debounce de 100 ms y `ResizeShell` solo si cambian columnas o filas; `scrollback` de 5000 líneas.
- **Teclado:** en macOS, Ctrl y ⌥ son de la shell (⌥ escribe `@`, `[`, `{` en teclados españoles) y todo ⌘ es de la app (⌘C/⌘V por el menú Edición; ⌘K limpia, ⌘A selecciona todo). En Linux y Windows, Ctrl es de la shell salvo Ctrl+⇧C / Ctrl+⇧V (copiar y pegar) y los atajos de la app con ⇧ o Alt (⇧N, ⇧S, ⇧F, Alt+N, Alt+P). Ctrl+` siempre cambia de terminal; Ctrl+J es de la shell en Linux y Windows.
- **Seguridad:** ejecución arbitraria por diseño, como `RunTerminalCommand`: la PTY **solo** recibe lo que da `term.onData` (teclas, pegados y las respuestas estándar del terminal). Los enlaces de la salida (OSC 8 y detectados) **nunca navegan el WebView** (`linkHandler` vacío); el título (OSC 0/2) se limpia de caracteres de control y se corta a 80. Nada se construye a partir de documentos, logs o nombres de archivo.

## 4.3.5 SyncTeX: navegación bidireccional (Sección 16)
- **Compilación:** latexmk lleva ahora `-synctex=1` (escribe `<doc>.synctex.gz` junto al PDF). `<doc>.synctex(busy)`, que existe solo mientras TeX escribe, se filtra del explorador y del watcher.
- **Backend (`internal/compiler/synctex.go`):** `system.FindBinary("synctex")`, sin shell, con límite de 5 s y en la carpeta del PDF.
  - Hacia delante: `synctex view -i <línea>:0:<archivo> -o <pdf>`. Toma el **primer** registro; `h`/`v` son el borde izquierdo y la línea base, `W`/`H` el ancho y el alto, así que la caja empieza en `v − H`.
  - Hacia atrás: `synctex edit -o <página>:<x>:<y>:<pdf>`. `Input` puede venir relativo a la carpeta del PDF: se convierte en absoluto, se limpia y se valida dentro del proyecto.
  - **Errores silenciosos:** sin `.synctex.gz`, sin binario, con la salida vacía o con un código distinto de 0 → `found: false` (se registra en el log), nunca un error de JavaScript. La UI muestra un aviso discreto en la barra de la vista previa ("compila con ⌘S…").
  - Se usa el PDF del **objetivo de compilación**: con archivo principal, hacia delante desde un capítulo salta al lugar correcto del documento completo.
- **Hacia delante (código → PDF):** ⌘-clic (Ctrl-clic en Linux y Windows) en una línea del editor, o **⌘⌥J / Ctrl+Alt+J** desde la línea del cursor → `sync.highlight` → `Preview` cambia a esa página si hace falta, dibuja un recuadro ámbar que se desvanece (1,8 s) y lo centra con un scroll.
- **Hacia atrás (PDF → código):** doble clic en el `<canvas>`. La posición en CSS se divide por `rendered.cssScale` (píxeles CSS por punto PDF, guardado en cada render) → `SyncTexBackward` → `sync.reveal` + `workspace.currentFilePath`. Si es otro archivo, el `Editor` lo carga (guardando antes el actual) y luego selecciona la línea y la centra.
- **Limitaciones:** las coordenadas suponen un `MediaBox` con origen 0,0 (lo normal en LaTeX); usa los datos de la **última** compilación, así que tras editar puede desviarse unas líneas hasta compilar de nuevo. Solo se muestra una página: la vista previa salta de página, no hace scroll continuo.

## 4.3.6 Terminal híbrida: comandos internos `ci` (Sección 17)
La terminal integrada es **híbrida**. `RunTerminalCommand` mira la primera palabra de la línea (sin contar los espacios iniciales):
- **`ci …` (palabra reservada, *Creative Ink*):** la resuelve `internal/ci` en Go, **sin shell del sistema ni `make`**. Las herramientas (`xelatex`, `bibtex`, `latexmk`) se ejecutan directamente con `os/exec`, resueltas con `system.FindBinary` y con `system.ToolPATH()`; los archivos se borran con `os.Remove` y `filepath.Glob`. Funciona aunque no haya una carpeta abierta (por ejemplo, `ci help` o `ci config`).
- **Cualquier otra línea:** se ejecuta en la shell del sistema (`sh -c` / `cmd /c`), como en §4.3.4.

Los comandos se aplican al **archivo principal (★)** o, si no hay, al `.tex` abierto, y se ejecutan en la carpeta de ese archivo. Son la traducción del Makefile de la tesis:

| Comando | Equivale a (Makefile) | Qué hace |
|---------|-----------------------|----------|
| `ci help` | `make ayuda` | Lista los comandos |
| `ci config [list]` | — | Cada clave con su valor efectivo y de qué capa sale (por defecto, usuario, proyecto) |
| `ci config autocompile [on\|off] [--project]` | — | Ver o cambiar `compile.auto` (**apagada por defecto**). Con `--project` solo para el proyecto abierto (gana sobre el valor del usuario) |
| `ci config get\|set\|unset <clave> [valor] [--project]` | — | Forma general; `unset` quita el valor de esa capa. Avisa si el proyecto oculta tu valor de usuario. `get` muestra además los valores permitidos (`enum`) y en qué capas se guarda |
| `ci config add\|remove <clave> <valor> [--project]` | — | Claves de tipo lista (Sección 25): añade o quita un elemento. En `set`, una lista se escribe separada por comas (`set templates.sources https://a/index.json,https://b/index.json`). Quitar el último vuelve al valor por defecto |
| `ci compile rapido` | `make rapido` | El motor de `compile.engine` con `-interaction=nonstopmode -synctex=1 <doc>.tex` (una pasada) |
| `ci compile borrador` | `make borrador` | Dos pasadas del motor con `… "\def\borrador{}\input{<doc>}"` (la primera puede fallar). Requiere que el preámbulo use `\borrador` |
| `ci compile solo <capítulo>` | `make solo CAP=…` | Dos pasadas del motor con `-jobname=<doc>_<carpeta> "\def\SoloCapitulo{<capítulo>}\input{<doc>}"` → `<doc>_<carpeta>.pdf` |
| `ci compile completo` | `make pdf` | Motor → BibTeX/Biber → motor → motor (Biber para `biblatex`, salvo `backend=bibtex`, o si existe `<doc>.bcf`; las pasadas intermedias del motor pueden fallar) |
| `ci guide` | — | Genera `<UserConfigDir>/creative-ink/guide/ci-guia.tex` **recorriendo el registro** (cada comando, su uso, su descripción y sus formas), lo compila con el orquestador y lo muestra en la vista previa (`preview:show`). Solo usa el núcleo de LaTeX (funciona con BasicTeX) |
| `ci status` | — | Carpeta, ubicación (repositorio, documento rápido o ⚠ fuera), git, sincronización, objetivo de compilación, confianza, `compile.auto` y los avisos de ubicación (los mismos mensajes que el historial de la Terminal CI) |
| `ci terminal` | — | Abre la terminal del sistema en la carpeta del proyecto (`OpenSystemTerminal`) |
| `ci clean tikz` | `make tikz-clean` | Borra `*.pdf`, `*.md5`, `*.log` y `*.dpth` de `Figures/TiKz_Libraries/externalized/` |
| `ci clean all` | `make limpiar-todo` | `latexmk -C <doc>.tex` (con `-norc` si el `.latexmkrc` no es de confianza) y los restos (`.brf`, `.run.xml`, `.idx`, `.ilg`, `.ind`, `.blg`, `.bbl`, `.xdv`). Borra también el PDF |

Las comillas simples o dobles agrupan argumentos con espacios. Dentro del grupo, duplica la comilla de apertura para escribirla. La barra invertida siempre es literal, como en `DIR="C:\Mi carpeta\"`.

**Diferencias deliberadas con el Makefile:**
- **`ci compile solo` usa `-jobname`.** El Makefile compila sobre `tesis.pdf` y luego lo renombra, así que **borra el PDF completo**. Con `-jobname`, el capítulo sale en un PDF aparte, con sus propios `.aux`, y el documento completo no se toca.
- **`-no-shell-escape` en los proyectos del catálogo** (`Env.NoShellEscape`): va en cada pasada del motor, tras `-synctex=1`; BibTeX/Biber no la reciben. Las plantillas externas **sí** se compilan con `ci compile` y `ci clean` (decisión 9).
- **Sin `--shell-escape`**, que el Makefile usa para externalizar TikZ: permitiría al documento ejecutar comandos del sistema. Si la caché de TikZ ya existe funciona igual; si no, haría falta una opción explícita (pendiente de decisión del usuario).
- **Se añade `-synctex=1`** a cada pasada del motor configurado para que SyncTeX siga funcionando tras una compilación manual.
- **`<capítulo>` se valida** (`^[A-Za-z0-9_][A-Za-z0-9_./-]*$`, sin `..`) porque se inserta en código TeX y en `-jobname`.
- **Sin `ci check` ni `ci formatear`:** dependen de scripts propios del proyecto (`tools/*.py`). El núcleo solo incluye comandos nativos de LaTeX, del sistema o de Go; esas funciones llegarán como **plugins** (§4.6).

**Integración con el resto de la app:**
- **Mismo candado que latexmk:** `ci compile` y `ci clean` corren con `compiler.RunPasses` / `WithCompileLock`, así que nunca se solapan con la compilación automática (que esperará). La copia de la instantánea del PDF también se hace con el candado tomado, tanto desde el worker como desde `ci compile`.
- **Límites:** `ci compile` y `ci clean` tienen 10 min (`ManualBuildTimeout`, no los 30 s de la shell). "Detener" o Ctrl+C los cancelan.
- **Vista previa:** `rapido`, `borrador` y `completo` emiten `compile:started` / `compile:finished` (con `pdfVersion` y la duración real), así que la vista previa se actualiza sin cambios en Svelte y el disparador adaptativo aprende el coste real. Un fallo también emite `compile:finished` (`success: false`). `solo` no toca la vista previa (genera otro PDF).
- **Salida compacta:** una línea por pasada (`▶ …`, `✓ 3.2 s` / `✗ falló`), con los errores de TeX o las últimas 15 líneas si algo falla. **En la UI (2026-12-15):** cada comando es un bloque con `CI ❯`, el comando y su estado a la derecha, y un borde a la izquierda: neutro si va bien o sigue corriendo, `--warning` si se canceló o superó el tiempo, `--danger` si falló. Las líneas se colorean según la marca de Go con que empiezan: `▶` y `→`/`✓` en texto principal, `✗` y `!` en `--danger`, `⚠` en `--warning`. Siempre como texto, nunca HTML. Con más de 64 KB de salida, texto plano sin colores.
- **Progreso y salida completa (Sección 20, opciones B y C):** la salida de cada pasada **no se guarda en memoria**. Va en streaming a un archivo en disco (`core.OutputSpool`, carpeta temporal privada, 8 ejecuciones, 64 MB como mucho por ejecución), y Go solo conserva una cola de 256 KB para el resumen de errores. Del mismo flujo se extrae el progreso, que llega como `terminal:progress` (pasada, herramienta, página `[n]` y total esperado leído del `.log` anterior: "Pasada 2/4 · xelatex · página 143 de 212 · 34 s", con una barra). El botón **"Salida completa"** de cada comando lee del disco con `ReadTerminalOutput` (trozos de 64 KB; cada 500 ms mientras sigue corriendo; en la vista, los últimos 256 KB). Los comandos de la shell también se guardan en disco (`ExecuteCommandStream`).

**Registro de comandos (Sección 22, §4.6 paso 4):** `internal/ci/registry.go` declara cada comando (`CommandDef`: `Name`, `Usage`, `Description`, `Subcommands`, `RequiresTrust`, `Run`). `ci.Run` despacha por el registro y rechaza un comando `RequiresTrust` si la carpeta no es de confianza (`ErrNeedsTrust`). De él salen `ci help`, la guía de `ci guide` y `ListTerminalCommands`. En la Terminal CI, Tab completa: con una coincidencia la escribe (y se ve en gris antes); con varias, completa el prefijo común y abre un menú que Tab recorre.

**Seguridad: confianza en el `.latexmkrc` (Sección 21, §4.6 paso 3).** latexmk lee el `.latexmkrc`/`latexmkrc` de la carpeta en la que corre, y ese archivo es **código Perl**. Una carpeta con uno que el usuario no ha aceptado (`untrusted`) se compila siempre con `latexmk -norc` (también `ci clean all`) y **nunca automáticamente**. La UI muestra un banner con "Confiar y recompilar" / "Mantener restringido".

| Comando | Qué hace |
|---------|----------|
| `ci trust [status]` | Carpeta, estado (de confianza, sin confianza o restringida), archivos rc y el hash **actual** frente al **confiado** (avisa si el archivo cambió desde que confiaste) |
| `ci trust add` | Confía en el contenido actual: guarda su SHA-256 y quita una restricción. Si el archivo cambia, vuelve a estar sin confianza |
| `ci trust remove` | Restringe la carpeta: siempre `-norc` y sin volver a preguntar |

`ci compile …` ejecuta el motor configurado y BibTeX/Biber directamente, así que nunca lee el `.latexmkrc`.

## 4.6 Configuración, confianza y extensibilidad (diseño acordado el 2026-11-08)

### Decisiones del usuario (2026-11-08)
1. **Carpeta oculta del editor:** `<repo>/.creative-ink/` (config, plugins, plantillas, guía).
2. **Abrir un proyecto = abrir su carpeta.** La raíz del repositorio es solo el lanzador (pantalla de inicio).
3. **`tmp-Workspaces`:** nunca se borra nada automáticamente. Al empezar cada sesión se avisa de los documentos de más de 8 h; el usuario decide. Cada documento rápido va en su subcarpeta `unnamed-tmp1`, `unnamed-tmp2`…
4. **Nombres normalizados con `-`:** `My-Creative-Ink-Repository` y todas las carpetas que crea el editor.
5. **Plugins solo por usuario**, nunca en repositorios compartidos.
6. **La guía de `ci`** se genera y se compila automáticamente.
7. **Confianza:** se define en la instalación y se gestiona desde la terminal (`ci trust …`). Los proyectos creados por el editor son de confianza.

### Plan y estado
- [x] **Paso 1 — Estructura (Sección 18):** `.creative-ink/`, `tmp-Workspaces/`, pantalla de inicio (Nuevo proyecto, Documento rápido, proyectos, recientes, Abrir carpeta), plantilla de proyecto, migración del nombre y aviso de documentos rápidos antiguos.
- [x] **Paso 2 — Servicio de configuración por capas (Sección 20):** `internal/config` (claves tipadas) con capas por defecto < usuario (`settings.json`, `config`) < proyecto (`.creative-ink-meta`, `config`); `GetConfig`/`SetConfig`, `config:changed`, `ci config list|get|set|unset [--project]`. `compile.auto` está **apagada por defecto** y la respetan la UI (no programa el temporizador) y Go (`RequestCompile('auto')` se rechaza). `compile.engine` es un `enum` (`xelatex` por defecto, `pdflatex`, `lualatex`; alias `engine`) disponible en las capas de usuario y proyecto. El `autoCompile` antiguo de `settings.json` se lee como valor del usuario y desaparece al escribir. *Pendiente:* la capa del repositorio (`.creative-ink/config.json`) y más claves (límites de tiempo).
- [x] **Paso 3 — Confianza (Sección 21):**
  - `core.GetTrustStatus`/`TrustProject`/`UntrustProject`, con `TrustedProjects` (ruta real → SHA-256 de los rc) y `RestrictedProjects` en `settings.json`;
  - tres estados: `trusted` (sin rc, o el hash coincide), `untrusted` (rc nuevo o cambiado) y `restricted` (el usuario dijo que no);
  - `latexmk -norc` mientras no sea `trusted`; `compile.auto` rechazado si `untrusted`;
  - `ci trust status|add|remove`, banner en la UI y `WorkspaceState.trustStatus/trustFiles`.
  - *Pendiente:* elegir la política en la instalación (hoy, por defecto, se pregunta por cada carpeta con rc), y que los proyectos creados por el editor nazcan confiados (hoy no traen `.latexmkrc`, así que ya lo son).
- [x] **Paso 4 — Registro de comandos `ci` (Sección 22):** `internal/ci/registry.go` y `ci.Info()`/`ListTerminalCommands`; `ci help` generado; `ci guide` (guía `.tex` del registro, compilada y mostrada con `preview:show`, en `<UserConfigDir>/creative-ink/guide/`); autocompletado con Tab y menú en la Terminal CI; plantillas de proyecto del repositorio y del usuario (`CreateProjectFromTemplate`).
- [ ] **Paso 5 — Host de plugins** (JSON-RPC por stdio, manifiesto con contribuciones y capacidades).

### Diseño pendiente (pasos 3 a 5)
El análisis original del 2026-11-08 quedó resuelto en los pasos 1 y 2: `compile.auto` por proyecto con respaldo del usuario, configuración del proyecto en `.creative-ink-meta` y orden 1 → 2 → 3 → 4. Queda como referencia para lo que falta:
- **Confianza (paso 3):** almacén del usuario con la ruta real de la carpeta y el **hash del `.latexmkrc`** (si cambia, por ejemplo tras un `git pull`, se vuelve a preguntar). Una carpeta sin confianza y con `latexmkrc`/`.latexmkrc` se compila en **modo restringido** (`latexmk -norc`, con los rc del sistema y del usuario explícitos con `-r`), sin compilación automática y sin `shell-escape`. Una franja discreta en la UI ofrece "Confiar en esta carpeta"; en la terminal, `ci trust` / `ci trust status` / `ci untrust`. Sin `.latexmkrc` no se pregunta nada.
- **Registro de comandos `ci` (paso 4):** hecho en la Sección 22. Los plugins añadirán sus comandos al mismo registro.
- **Host de plugins (paso 5; el modelo sigue sin decidir):** recomendación, procesos externos con JSON-RPC por stdin/stdout, al estilo LSP. Un manifiesto declara contribuciones (comandos `ci <plugin> …`, claves `plugin.<id>.*`) y capacidades (leer o escribir en el proyecto, herramientas, red). `ci check` y `ci formatear` (los `tools/*.py` de la tesis) serían el primer plugin.
- **Claves de configuración:** existe `compile.engine` (`xelatex`\|`pdflatex`\|`lualatex`); siguen previstas `compile.timeoutMs` y `compile.shellEscape` (requerirá confianza).
- **Claves de la terminal (PTY, 2026-12-15):** `terminal.shell` (alias `shell`), `terminal.fontFamily` (alias `terminalfont`) y `terminal.fontSize` (alias `terminalsize`, 8–40), tipo `string`, **solo en la capa del usuario** (un proyecto clonado nunca elige el programa que se ejecuta al abrir una terminal). Vacías = la shell del sistema y el perfil de Terminal.app.
- **Tipos de clave (Sección 25):** `bool`, `enum` (`Key.Values`, sin distinguir mayúsculas al escribir), `string` (texto libre que valida la clave; terminal PTY) y `list` (lista de textos; cada elemento lo valida la clave, nunca lleva comas porque la coma separa en la terminal). Cada clave declara sus capas (`Key.Scopes`): **`templates.sources`** (alias `sources`, URLs `https://` sin usuario, contraseña ni `#`) **solo se guarda en la capa del usuario** y un valor de proyecto se ignora, así un repositorio clonado nunca puede añadir un catálogo.

## 4.7 Proyectos fuera del repositorio: ubicación, git, importar y guardar en otra ruta (Sección 23, 2026-11-10)

### Reglas acordadas con el usuario (2026-11-10)
- **Antes de abrir** una carpeta que no es del repositorio (⌘O, un reciente, Guardar como en otra ruta), Go revisa si está **bajo git** (`.git` en ella o en una carpeta padre; nunca cuentan la carpeta personal ni la raíz del disco, para que un repositorio de *dotfiles* en `~` no marque todo).
  - **Sin git → aviso ligero** (`info`): no afecta a la integridad; **sugiere** copiarlo al repositorio, solo como sugerencia.
  - **Con git → aviso fuerte** (`warning`, color de aviso): **no se recomienda copiar** (la copia y el original divergirían) y explica cómo guardar en git (`git status` → `git add -A` → `git commit -m` → `git push`).
  - **Si aun así se copia** un proyecto con git (fase 2), la copia lleva un **archivo de comentario** (`COPIA-DE-GIT.md`, `core.GitCopyNoteFile`) y la terminal muestra el aviso `git-copy`: se trabaja con una copia y hay que guardar en git para llevar los cambios al original.
  - Los textos son un **set de mensajes por defecto** en Go (`core/location_messages.go`: `external`, `external-git`, `synced`, `git-copy`); la UI solo los muestra.
- **Fuera del repositorio todo funciona igual**: compilación, Terminal CI, Shell, SyncTeX y confianza.
- **Carpetas sincronizadas** (iCloud Drive, Dropbox, OneDrive, Google Drive, `~/Library/CloudStorage/…`): **solo se avisa** (`synced`), nunca se bloquea.
- **Importar:** se ofrecen **las dos formas**, "Copiar a Creative-ink" y "Abrir en su ubicación". `.git` **sí se copia**. Antes de copiar **siempre** se informa del tamaño (sean KB o GB); por encima de **2 GB**, un aviso grande de que puede tardar.
- **Aviso en la terminal:** una entrada en el historial de la Terminal CI. *Cambio del 2026-12-15:* la franja fija sobre la entrada se quitó (no se podía cerrar y repetía el historial).
- **`.latexmkrc` importado:** se copia, pero **sin confianza** (banner "Confiar y recompilar").
- **Guardar como fuera de la carpeta, con varios archivos:** **las dos cosas**, preguntar en el momento ("Solo este archivo" / "El proyecto entero") y un comando aparte "Guardar proyecto como…".

### Fase 1 — Ubicación y avisos (hecha, rama `DEV-feat-Ubicacion-proyectos`)
- `core.ClassifyLocation(repo, carpeta)` → `ProjectLocation` (`repository`, `quickdoc` o `external`, más `gitRoot`, `syncService` y `notices`). `App.setWorkspace` la calcula **una vez por cambio de carpeta** y la guarda con el resto del estado (`a.location`); viaja en `WorkspaceState.location`.
- **Sincronización** (`core.SyncService`, solo mira rutas): `Mobile Documents` (iCloud), `Library/CloudStorage/<Servicio>-…`, el "Escritorio y Documentos" de iCloud y nombres de carpeta conocidos en cualquier SO (`Dropbox`, `OneDrive`, `OneDrive - Empresa`, `Google Drive`…).
- **Carpetas demasiado amplias** (`core.CheckProjectFolder` → `ErrBroadFolder`): raíz del repositorio, `.creative-ink`, `tmp-Workspaces`, la carpeta personal, Escritorio/Descargas/Documentos (nombres en inglés y en español), la raíz de un disco y `/Volumes/<disco>`, `/mnt/<disco>`, `/media/<usuario>/<disco>`. Se rechazan en ⌘O, en `OpenProject` (un reciente antiguo) y en Guardar como **antes de escribir**; la pantalla de inicio deja de listarlas en recientes.
- **Terminal (desde el 2026-12-15):** al abrir una carpeta con avisos, `noteLocation()` añade al historial de la Terminal CI una entrada por aviso (`NoticeList`: ligera = borde neutro; fuerte = borde de aviso y fondo `--warning-soft`; con los pasos de git), con la indicación "Escribe `clear` (`cls` en Windows) para quitar este aviso". `clear`/`cls` la borra como cualquier salida y `ci status` la vuelve a mostrar. La pestaña Terminal (PTY) no los muestra: su `clear` es de la shell. Antes había una franja fija (`LocationBanner.svelte`) sobre las dos terminales.
- **Pantalla de inicio:** los recientes externos llevan la etiqueta "fuera del repositorio" (ligera) o "git · fuera del repositorio" (fuerte).

### Prueba manual de la Fase 1 (2026-11-11, `Trabajos-Maestria-Urbanismo`)
**Caso real:** un repositorio git de 1,8 GB (640 MB de `.git`) con unos 30 documentos (`<Semestre>/<Materia>/<Trabajo>/main.tex`, cada uno con `Latex/`, `secciones/`, `img/`), 389 `.tex`, 207 `\includegraphics`, sin `.latexmkrc`, y un `Makefile` en la raíz que compila con `pdflatex` (`-jobname=main`, `\def\ColorTema{…}\input{main}`) y crea documentos nuevos desde `DocumentosPlantilla/` (`make nuevo-ensayo|nueva-presentacion|… DIR=<ruta>`).
- **Resultado:** el usuario confirma que abrir la raíz en su sitio funciona bien con un proyecto grande (aviso fuerte de git, "Proyecto grande", compilación por documento en su propia carpeta).
- **Regla del usuario para este tipo de carpeta:** una **colección de documentos** bajo git **no se importa como un todo**: se abre en su ubicación. Un documento suelto (una subcarpeta) **sí** se debe poder copiar al repositorio de Creative-ink.

**Observaciones del usuario (para retomar; no son de la Fase 2 en sentido estricto):**
1. **Crear carpetas y archivos desde la UI:** el explorador no permite crear una carpeta (p. ej. `CuartoSemestre/Coloquio-2027-1`) ni un archivo en una carpeta concreta con clics; ⌘N abre un diálogo. Hoy se puede desde la **Shell**: `mkdir -p CuartoSemestre/Coloquio-2027-1` o, con la estructura de la plantilla, `make nueva-presentacion DIR=CuartoSemestre/Coloquio-2027-1 COLOR=Teal` (el `_scaffold` del Makefile solo hace `mkdir` + `cp -r`: tarda menos de 1 s). El explorador se actualiza solo (fsnotify). *Propuesta:* "Nueva carpeta…" y "Nuevo archivo…" en el menú contextual del explorador, con `core.Slugify`, dentro de la carpeta abierta y sin sobrescribir.
2. **Makefile:** la Shell **sí** ejecuta `make` (`sh -c`, `/usr/bin/make`), pero con el límite de **30 s** y sin TTY: un `make Document DIR=…` (pdflatex → bibtex → pdflatex × 2) se cortará en documentos medianos, y no tiene la barra de progreso de `ci compile`. Para eso hoy: "Terminal del sistema". *Ideas:* un límite mayor para comandos largos, o `ci make <objetivo>` con el límite de `ci compile` (10 min) y progreso. **Un Makefile es código del proyecto**: un `ci make` debería exigir confianza (`RequiresTrust`), igual que el `.latexmkrc`. Encaja también con el futuro modelo de plugins.
3. **Git es confuso:** no queda claro qué funciona en la Shell y qué necesita la terminal del sistema. En la Shell funcionan `git status`, `git add`, `git commit -m "…"` y `git log`; **no** funcionan los comandos interactivos (`git commit` sin `-m` se aborta por `GIT_EDITOR=true`, credenciales por HTTPS fallan por `GIT_TERMINAL_PROMPT=0`). `git push` por SSH (este repositorio usa `git@github.com-personal:…`) depende de que la clave esté en el ssh-agent o el llavero de macOS: sin TTY no puede pedir la frase de paso. *Propuesta:* una guía corta en la pestaña Shell (qué funciona aquí y qué abrir en la terminal del sistema), y más adelante `ci git status|save|push` con mensajes claros.
4. **Guardar un archivo que no es de LaTeX recompila el documento** (observado el 2026-11-11 con `CLAUDE.md` en la raíz: se recompiló `PresentacionTemaAutismo/main.tex`, el último `.tex` abierto). No es un error en sí (el resultado se ignora), pero es un **fallo en la detección del tipo de archivo**: ⌘S (`saveDocument`, `actions.js`) y el temporizador automático (`Editor.svelte`) llaman a `RequestCompile` sea cual sea el archivo activo. La regla de la Sección 19 ("guardar un `.bib` recompila el documento") se aplicó a **todo** archivo de texto. *Propuesta:* que Go decida si un guardado afecta al objetivo: solo la familia TeX (`.tex`, `.sty`, `.cls`, `.bib`, `.bst`…) o, mejor, los archivos que la última compilación leyó (`<doc>.fls`, que latexmk escribe con `-recorder`); un `.md`, `.txt` o `README` solo se guarda. La vista previa de Markdown y otros formatos queda para los **plugins** (usuarios avanzados); el núcleo solo cubre lo básico.

**Pendiente de decidir antes de la Fase 2 (análisis del 2026-11-10 con este repositorio):**
- **Colecciones:** si la carpeta elegida tiene varios documentos en subcarpetas distintas, no ofrecer "Copiar" para el todo, solo "Abrir en su ubicación" ("contiene N documentos: importa la carpeta de uno").
- **Documento dentro de un repositorio git** (`.git` en un padre): la copia no lleva historial; hace falta una variante del aviso `git-copy` ("copia de una parte del repositorio git X") y la nota `COPIA-DE-GIT.md`.
- **Referencias fuera de la carpeta** (aquí `Presentacion_Humedales` → `../Ensayo_Humedales/img/`, 9 imágenes; `RegeneracionRecintosHistoricos` → `../MapasQgis/`, 7 PDFs): (a) avisar y copiar igual, (b) copiar esos archivos dentro y reescribir las rutas solo en la copia, (c) impedirlo. Recomendado: (a) en la Fase 2, (b) más adelante.
- **Motor:** estos documentos son de `pdflatex` (`inputenc`/`fontenc`) y Creative-ink compila siempre con `xelatex`. Adelantar `compile.engine`, con detección por `% !TEX program = …` o por `inputenc` sin `fontspec`.
- **`.creative-ink-meta` en un repositorio ajeno:** marcar ★ o `ci config --project` lo crea dentro del repositorio git del usuario (aparece sin seguimiento en `git status`). Decidir si en carpetas externas con git se guarda fuera (p. ej. en la configuración del usuario, por ruta real) o si basta con avisar.

### Fase 2 — Importar proyecto (hecha el 2026-11-11, en la misma rama `DEV-feat-Ubicacion-proyectos`; pendiente de prueba manual)
**Decisiones aplicadas** (las recomendadas en el análisis del 2026-11-10): una **colección** (sin documento en la raíz y varios en subcarpetas distintas; las figuras `\documentclass{standalone}` no cuentan) **no se copia**, solo se abre en su ubicación; un documento **dentro** de un repositorio git (`.git` en un padre) se copia **sin historial** y con la variante del aviso `git-copy` ("forma parte del repositorio git X"); las **referencias fuera de la carpeta** se avisan y se copia igual (opción a). `\graphicspath{{img/}{../../../Img/}}` cuenta: en `Trabajos-Maestria-Urbanismo` todos los documentos usan los escudos de `Img/` de la raíz.
- **UI:** pantalla de inicio → "Importar proyecto…" → `ImportDialog.svelte`. Sin git, la acción principal es "Copiar a Creative-ink"; con git, "Abrir en su ubicación" (y "Copiar de todos modos" como secundaria); en una colección, solo "Abrir en su ubicación". La casilla del historial (`.git`) viene marcada. Durante la copia: barra, archivos y MB, y "Cancelar la copia".
- **Copia (`core.CopyTree`, compartida con las plantillas):** nunca sigue enlaces simbólicos, salta los auxiliares de LaTeX (`.aux`, `.synctex.gz`…), las carpetas ocultas (`.vscode`, `.claude`…) y `node_modules`; conserva `.latexmkrc`, `.gitignore`, `.gitattributes`, `.creative-ink-meta`…; copia `.git` **solo si es una carpeta** (un `.git` *archivo* de un worktree apunta al repositorio original y los comandos de git en la copia actuarían sobre él); conserva los permisos (scripts, hooks); **no sustituye `{{TITULO}}`** (solo las plantillas). El resumen cuenta exactamente lo que se copia.
- **Al terminar (`core.FinishImport`):** `.creative-ink-meta` guarda el archivo principal y `imported: { from, gitRoot, withHistory }`; con git se escribe `COPIA-DE-GIT.md` y, **cada vez que se abre la copia**, la terminal muestra el aviso `git-copy` (`ClassifyLocation` lo lee del meta). El `.latexmkrc` llega sin confianza (banner).
- *Detalle original del diseño:*
- `InspectImport()`: Go abre el diálogo y **se queda la ruta** (la UI recibe un `importId`). Análisis en segundo plano: nombre propuesto, archivos, **tamaño total** y espacio libre, candidatos a archivo principal, referencias que salen de la carpeta (`../`, rutas absolutas), `.latexmkrc`, `.git` (tamaño), enlaces simbólicos y textos no UTF-8.
- `InspectImport()`: Go abre el diálogo y **se queda la ruta** (la UI recibe un `importId`). Análisis en segundo plano: nombre propuesto, archivos, **tamaño total** y espacio libre, candidatos a archivo principal, referencias que salen de la carpeta (`../`, rutas absolutas), `.latexmkrc`, `.git` (tamaño), enlaces simbólicos y textos no UTF-8.
- Resumen en la UI con el tamaño **siempre** visible y el aviso grande por encima de 2 GB; con git, el aviso fuerte y "Abrir en su ubicación" como opción destacada.
- `ImportProject(importId, opciones)`: asíncrono (`import:progress`, `import:finished`, cancelable), copia a `<repo>/.creative-ink/importing/<id>/` y `os.Rename` al final; el original nunca se toca. `core.CopyTree` común con las plantillas, **sin sustituir marcadores** en la importación. Copia `.git`, `.latexmkrc` (sin confianza), `.gitignore` y el PDF del principal; no copia auxiliares ni `.synctex.gz`. Con git, escribe `COPIA-DE-GIT.md` y la terminal muestra `git-copy` (se guardará el origen en `.creative-ink-meta`).

### Repositorios ya hechos, pantalla de inicio cerrable y arrastrar desde el sistema (2026-11-11; pendiente de prueba manual)
Decisiones del usuario (2026-11-11): modo colección **sí**; al cerrar la pantalla de inicio, **reutilizar** un documento rápido intacto; al arrastrar algo de fuera, un menú **"¿Qué desea hacer?"** (Copiar a Creative-ink / Abrir en su ubicación) **con los avisos de siempre** (tamaño, git…); "Nueva ventana" con **⌘N** (pendiente: decisión 4 y el choque con ⌘N "Nuevo archivo"); todo esto **antes** del rediseño de UI/UX.
- **Modo colección** (`core.DetectCollection`, en `ClassifyLocation`): sin documento en la raíz y documentos en dos o más subcarpetas (las figuras `standalone` no cuentan; como mucho 20 000 entradas y 8 niveles, y se para en cuanto lo sabe). Aviso ligero "Colección de N documentos".
- **Objetivo de compilación por documento** (`core.RootDocumentFor`, para **todos** los proyectos): un `.tex` con `\documentclass` se compila a sí mismo; uno sin él (un capítulo, una sección) compila el `main.tex` más cercano hacia arriba, o el único documento raíz de esa carpeta; con varios, gana el último abierto (y si no, el propio archivo, como antes). Se calcula **una vez** al abrir el archivo (`App.texTarget`), no en cada petición del visor. Antes, abrir una sección suelta la compilaba a ella y fallaba. En una colección no hay ★ (el explorador no lo ofrece y `SetMainFile` lo rechaza) y el detector de proyecto grande mide **el documento abierto**, no toda la raíz.
- **Pantalla de inicio cerrable:** el ✕ (y Escape) está siempre. Sin proyecto, `OpenBlankDocument` reutiliza el documento rápido intacto más reciente (`core.ReusableQuickDoc`) o crea uno: cerrar y volver a abrir no llena `tmp-Workspaces`.
- **Arrastrar desde el sistema** (`EnableFileDrop` + `runtime.OnFileDrop`; Wails 2.17.1 lo da en los tres SO y solo intercepta arrastres con archivos del sistema, así que el explorador → panel secundario sigue igual):
  - Un archivo de texto de la carpeta abierta → se abre en el panel bajo el cursor (`data-pane`).
  - Un proyecto del repositorio (o una subcarpeta o archivo suyo) → se abre su proyecto, sin preguntar.
  - Cualquier otra carpeta o archivo de texto → "¿Qué desea hacer?" (`ImportDialog`, mismo análisis y avisos). Copiar una carpeta = importar; copiar un archivo = un documento rápido nuevo con ese archivo (y `COPIA-DE-GIT.md` si venía de un repositorio git). Abrir en su ubicación: la carpeta; para un archivo, su carpeta si es de proyecto o, si es el Escritorio o Descargas, **solo ese archivo** (modo archivo suelto: árbol de un archivo, sin vigilar ni analizar la carpeta, sin crear archivos, sin ★ ni `ci config --project`, auxiliares junto al archivo; aviso fuerte "Archivo suelto").
  - Binarios, carpetas demasiado amplias, la carpeta ya abierta o una importación en curso → aviso breve (`Toast.svelte`). Varios elementos → se usa el primero.
  - **Arreglo:** soltar un archivo del sistema sobre el editor insertaba su contenido en el documento abierto (CodeMirror lee los archivos soltados) y el autoguardado lo habría escrito. `guardSystemDrops()` hace `preventDefault` en captura (sin `stopPropagation`: en Windows, Wails necesita el evento para pasar las rutas a Go).
- **Varios procesos** (barreras que ya hacían falta: Linux/Windows permiten abrir la app dos veces): `UpdateSettings` escribe bajo `core.LockFile(settings.json.lock)` (antes, dos ventanas se pisaban recientes, **confianza** y configuración); cada importación en curso tiene su `importing/<id>.lock` y `cleanStaleImports` solo borra copias cuyo bloqueo está libre (antes habría borrado la copia en curso de otra ventana); los documentos rápidos usan `Mkdir` y saltan al siguiente número si otra ventana lo tomó.
- **Nueva ventana y documento sin título (2026-11-11, decisión 4 = bloquear):**
  - **⇧⌘N `NewWindow`:** otra instancia de la app (Wails v2: una ventana por proceso), en su propia sesión (cerrar una no cierra la otra). Empieza en la pantalla de inicio.
  - **Bloqueo por proyecto** (`<UserConfigDir>/creative-ink/locks/<sha256 de la ruta real>.lock`, `core.TryLockFile`): `App.setWorkspaceMode` lo toma **antes** de cambiar nada y suelta el anterior; si otra ventana tiene esa carpeta (o ese archivo suelto), devuelve "ya está abierto en otra ventana de Creative-ink" y no cambia nada. Guardar como lo comprueba antes de escribir. El sistema lo libera si una ventana se cuelga; se suelta al cerrar (`shutdown`).
  - **⌘N documento sin título:** el panel principal muestra "Sin título" sin pasar por Go: no se autoguarda ni compila. ⌘S / ⇧⌘S → `SaveNewDialog` (diálogo en la carpeta abierta, nombre normalizado) y pasa a ser ese archivo sin recargar (`adopt`). Mientras tenga texto, el editor **no** cambia de archivo ni de proyecto (aviso) y cerrar la ventana pregunta "Cerrar sin guardar". Vacío, se descarta solo. El botón del explorador sigue pidiendo el nombre antes (`NewFileDialog`).
  - Pendiente: abrir un reciente o un proyecto **en** una ventana nueva (argumento `--folder`).
  - **Validado por el usuario el 2026-11-11** (⌘N, ⌥⌘N, ⇧⌘N con `wails build`, bloqueo entre ventanas).
  - **Por qué ⇧⌘N no funciona en `wails dev` (verificado en `internal/app/app_dev.go` de Wails 2.17.1) y no será un problema en producción:** en desarrollo, `wails dev` lanza la app con las variables `frontenddevserverurl` (Vite, `localhost:5173`) y `devserver` (el servidor de desarrollo **de la propia app**, `localhost:34115`). Una segunda instancia las hereda, intentaría abrir el mismo puerto (ocupado) y `wails dev` no la gestionaría, así que `NewWindow` devuelve un aviso (`devBuild`, tag `dev`). Con `wails build` la interfaz va empaquetada y cada ventana es un proceso completo. Se descartó lanzar la segunda instancia en dev con otro puerto (`devserver=localhost:0`): solo serviría para desarrollar y quedaría fuera de `wails dev`.
  - **Pendientes de empaquetado (no de la función):** con un AppImage de Linux, relanzar con `$APPIMAGE` (el ejecutable vive en un montaje temporal); en macOS sin firmar, la primera apertura pide confirmación como cualquier app descargada; Windows no necesita nada especial.

### Fase 3 — Guardar en otra ruta (pendiente, rama `DEV-feat-Guardar-proyecto`)
- Guardar como fuera de la carpeta en un proyecto de varios archivos: pregunta "Solo este archivo" / "El proyecto entero". Comando "Guardar proyecto como…" (copia la carpeta con `CopyTree`) y "Mover al repositorio" para un proyecto externo abierto (= importar la carpeta actual).

## 4.8 Catálogo de plantillas (Memorandum-tex): revisión de las notas (2026-11-11, pendiente)
**Estado:** revisión hecha (solo lectura) de `docs/Integration/` (`integracion-creative-ink.md`, `contrato-plantillas.md`, `guia-nueva-plantilla.md`, `MAP.md` de Memorandum-tex). **Se retoma al terminar el rediseño de UI/UX** (deuda #9), por decisión del usuario.

**Qué proponen las notas:** un catálogo remoto (índice en GitHub Pages, bundles zip en Releases); una librería Go externa (`Memorandum-tex/tools`, solo biblioteca estándar) que valida, resuelve parámetros, comprueba compatibilidad, descarga, verifica sha256 y extrae; Creative-ink la usaría desde `ci templates …`; los parámetros se aplican con un `ink-params.tex` generado. **Encaja** con la arquitectura (todo en Go, registro `ci`, sin shell, sin HTML externo), pero:

**Conflictos (verificados en el código):**
1. **Alta — confianza automática del `.latexmkrc` de cualquier plantilla listada** (`registry_app.go:110-120` no mira `Source`; `templateHiddenFiles` copia `.latexmkrc`). Hoy ya afecta a repositorios compartidos (plantillas de otra cuenta). Arreglo: confiar solo en `TemplateSourceUser`; una fuente nueva `TemplateSourceCatalog` nunca confía ni copia el rc. **✅ Corregido el 2026-11-15 (Sección 25):** `CreateProjectFromTemplate` solo confía si `chosen.Source == TemplateSourceUser`; test `TestRepositoryTemplateRCIsNotTrusted` (con `.latexmkrc` y `latexmkrc`). Queda para el catálogo: la fuente `TemplateSourceCatalog`, que tampoco copiará el rc.
2. **Alta — "requiere confianza" para `shellEscape`:** en Creative-ink una carpeta **sin** rc es `trusted` (`trust.go`), así que reutilizar `RequiresTrust` dejaría pasar `--shell-escape` en cualquier proyecto sin rc. `--shell-escape` sigue sin decidir. v1: plantillas con `shellEscape: true` bloqueadas.
3. Media — se compila al crear el proyecto (`openProjectFolder` → `compileOnOpen` con `compile.auto`); TeX puede **leer** cualquier archivo del usuario. Un proyecto de un catálogo de terceros no debe compilarse solo.
4. Media — claves `templates.sources` (lista) y `compile.engine` (enum): el servicio solo tiene `TypeBool` y una clave. Añadir tipos `enum`/`list`; `templates.sources` **solo en la capa del usuario** (un proyecto clonado no puede añadir catálogos).
5. Media — integridad: el sha256 viene del mismo índice (solo protege de corrupción). Fijar en el código la URL oficial; marcar el resto como "terceros"; valorar firma ed25519 del índice.
6. Media — repositorio compartido: `.creative-ink/templates` no es escribible para otras cuentas → lo descargado va a `<UserConfigDir>` (igual que los plugins).
7. Media — `Get` mezcla "almacén" y "proyecto": separar descarga sin parámetros al almacén y `CreateProjectFromTemplate` + `ink-params.tex` (con `O_EXCL`).
8. Media — el nombre del proyecto se escaparía dos veces (`EscapeTeX` en `templates.go` + `Resolve`).
9. Media — progreso: `terminal:progress` es de compilación y la terminal ejecuta un comando a la vez → evento propio (`templates:progress`).
10. Baja/media — `ci compile completo` usa siempre BibTeX (plantillas con Biber fallarían).
11. Media/baja — plataformas: rechazar nombres que solo difieren en mayúsculas; MAX_PATH en Windows; normalizar permisos al extraer.
12. Baja — contradicciones internas de las notas (modos en `ink-params.tex`, `\ifthenelse` vs `\inkIfTrue`, `--categoria` en español).
13. Baja — no subir el `replace` de `go.mod`: usar `go.work` local (el `go get` lo ejecuta el programador).

**Huecos:** ruta y espacio de nombres del almacén; caché del índice (`os.UserCacheDir()`); política de red (¿consultas en segundo plano?), modo sin conexión y privacidad; actualizaciones (¿una versión o varias?); `templates remove` solo con marca de procedencia; bloqueo entre ventanas al descargar (`core.LockFile`); licencias (logos UNAM/FES fuera de MIT-0; licencia de Creative-ink pendiente); motor (`compile.engine` no existe); contrato de `GetStartScreen`/`TemplateInfo` y evento `templates:changed`; galería (las imágenes nunca desde la red en el WebView); solape de `inkt check|format` con los futuros plugins `ci check`/`ci formatear`.

**Reutilizable:** `ListTemplates`/`CreateProjectFromTemplate`, `CopyTree`, el patrón `importing/<id>` + `os.Rename`, `Slugify`/`newProjectDir`/`EscapeTeX`, `ProjectMeta.Imported` (origen), servicio de configuración, confianza, registro `ci` y retrollamadas de `Env`, `OutputSpool`/cancelación, `LockFile`, `FindBinary`/`ToolPATH`, fixtures `escape-cases.json`.

**Preguntas para el usuario (pendientes):** (1) dónde guardar lo descargado (`<repo>/.creative-ink/catalog/<fuente>/<id>/`, o `<UserConfigDir>` si el repositorio es compartido); (2) ¿red sin orden explícita?; (3) ¿bloquear `shellEscape: true` en v1? (recomendado); (4) ¿catálogos de terceros desde v1 o solo el oficial?; (5) ¿`compile.engine` antes del catálogo?; (6) ¿una versión por plantilla o varias?; (7) ¿limitar la confianza automática a las plantillas del usuario? (recomendado, arregla el hueco actual); (8) ¿galería en la UI en el MVP?

**Fases sugeridas:** decisiones + esta sección → prerrequisitos (confianza por fuente, tipos de configuración, `compile.engine`, detectar pdflatex/lualatex/bibtex/kpsewhich) → esperar a la fase M2 de Memorandum (`go.work` local) → `ci templates list|search|info|packs|refresh` (solo lectura, caché, sin conexión) → `get` al almacén y `new` por el `App` → `pack|update|remove|sources` → verificación (`vet` en los 3 SO, `-race`, prueba manual con `wails build`) → documentación (MAP §3, §1, §4.3.6, CLAUDE.md).

### Segunda revisión (2026-11-13, notas de `Memorandum-tex/docs` y módulo `tools`)
- **Las notas vigentes están en `Memorandum-tex/docs/`**; la copia `docs/Integration/` de este repositorio es anterior.
- **Resuelto en las notas:** `shellEscape` bloqueado (contrato §3.1, `compat` → `blocked`), firma Ed25519 diseñada, colisiones por mayúsculas y cualquier `.latexmkrc` rechazados, `go.work` en vez de `replace`. Las 8 preguntas tienen respuesta en su §12.2 (descargas en un directorio del usuario; red solo con `ci templates …`; `shellEscape` bloqueado; terceros con `templates.sources` en la capa del usuario; `compile.engine` es prerrequisito C0; confianza solo en las plantillas del usuario; galería en una fase opcional C6), **salvo la 6** (¿una versión por plantilla o varias?), que sigue siendo del usuario.
- **Solo en papel:** de la librería existen `contract`, `params` y `compat`; **no** existen la firma, `bundle`/`SafeExtract`, `catalogtest` ni `client` (pasos 5–7 de M2). `ci templates list|info` espera a esos pasos.
- **Problemas nuevos para el lado de las plantillas:** la firma necesita protección contra índices antiguos (`generatedAt`), vínculo `id`/versión con lo pedido, verificación también desde la caché, revocación y una clave custodiada en un entorno protegido; el bloqueo de `shell-escape` es declarativo (V10 no se aplica a lo publicado, V39 `\write18` sin implementar) → **Creative-ink pasará `-no-shell-escape`**; el `id` de la fuente no debe decidir la carpeta del almacén.
- **Problemas para Creative-ink:** descartar el `.creative-ink-meta` del bundle y escribir el propio; `compat` necesita "motores instalados ∩ soportados" y no debe dar `ready` si la detección falla; separador de palabras con comillas en `ci` (`titulo="Mi tesis"`); Creative-ink no tiene número de versión; caché en `os.UserCacheDir()` (en Windows, `%LocalAppData%`).
- **Orden en Creative-ink (C0):** (1) ✅ confianza por origen de la plantilla; (2) ✅ `go.work`/`go.work.sum` en `.gitignore`; (3) ✅ tipos `enum`/`list` en el servicio de configuración y `templates.sources` solo de usuario (2026-11-15; `ci config add|remove`); (4) `compile.engine` en latexmk y `ci compile` (`completo` según la bibliografía); (5) detectar pdflatex, lualatex, bibtex y kpsewhich, y `HasFiles` con kpsewhich con `context` y límite de tiempo; (6) separador con comillas en `ci`; (7) primeros tests de integración sin red (`EscapeTeX` contra `escape-cases.json`, `compat.Evaluate` con las plantillas de prueba) tras `go work init` (lo ejecuta el programador).
- ~~**Preguntas pendientes para el usuario:**~~ respondidas el 2026-11-15 (abajo).

### Decisiones del usuario (2026-11-15)
1. **Una sola versión por plantilla (la "maestra"), dentro del repositorio** (responde también a `%LocalAppData%`: no aplica). Lo descargado del catálogo oficial vive en **`<repo>/plantillas-Memorandum-tex/<id>/`**, visible en el Finder. La maestra **no se edita**: no se restringe (sin permisos de solo lectura), simplemente la app nunca la abre como proyecto. Crear un proyecto **copia** la maestra a una carpeta nueva con el nombre del proyecto, igual que el `_scaffold` del Makefile de `Trabajos-Maestria-Urbanismo` (`make nuevo-ensayo DIR=… COLOR=…` = `mkdir` + `cp -r`), más el `ink-params.tex` con los parámetros. Actualizar sustituye la maestra entera (copia aparte + `os.Rename`); los proyectos ya creados no cambian.
2. **`-no-shell-escape` solo en los proyectos del catálogo** (oficial o de terceros), reconocidos por su origen en `.creative-ink-meta`. El resto sigue como hoy.
3. **Versión de Creative-ink: `1.0.0`** (propuesta; `compat` la compara con `minCreativeInk`). Va en una constante de Go y en `wails.json` (`info.productVersion`).
4. **Paquete nuevo `internal/integrations/`**, con una subcarpeta por integración para que no se mezclen al crecer (catálogo de plantillas primero). Mismas reglas que `internal/*`: sin Wails, con `context`, rutas inyectadas por `App`.
5. **Catálogos de terceros: sí**, pero **nunca** en `plantillas-Memorandum-tex/`: van en una carpeta aparte del repositorio, y todo lo que salga de ellos lleva el aviso **"Estás trabajando con una plantilla externa: se recomienda revisar el código antes de compilar."** (texto en `core/location_messages.go`, como los demás avisos).

6. **(a) Carpeta de terceros:** `<repo>/plantillas-externas/<fuente>/<id>/`, con `<fuente>` derivado de la URL (`github-com-fulano`), **nunca** del `id` que declara el catálogo.
7. **(b) Dónde se crea un proyecto: dos formas para todos los proyectos** (también "Nuevo proyecto" sin catálogo). Sin `DIR`, en `<repo>/<Nombre>/`; con `DIR=<ruta>`, en esa ruta (relativa = dentro de la carpeta abierta, como `make nueva-presentacion DIR=…`; absoluta = cualquier sitio que pase `core.CheckProjectFolder`, nunca dentro de las carpetas de plantillas). `DIR` no choca con los parámetros: sus claves empiezan en minúscula (`^[a-z][a-zA-Z0-9]{0,39}$`, `template.schema.json`). **Dos vías, una sola función en Go:** el comando `ci templates new <id> <nombre> [DIR=<ruta>] [clave=valor …]` para quien usa la terminal, y un **asistente** (ventanas paso a paso) en "Nuevo proyecto" para usuarios no expertos.
8. **(c) Ver una plantilla = previsualizarla.** Lo sencillo: abrir un **PDF precompilado** en la vista previa. La animación (CSS) es una idea para después, no un compromiso. Plan en "Vista previa de plantillas" (abajo).
9. **(d) Las plantillas externas solo se compilan desde la terminal** (`ci compile …`): ⌘S, el botón Compilar y la compilación automática **no** lanzan latexmk en un proyecto de un catálogo de terceros (se avisa cómo compilar). Permanente para ese proyecto (origen en `.creative-ink-meta`).
10. **(e) Repositorio compartido:** como otra cuenta puede escribir en `My-Creative-Ink-Repository`, cada usuario guarda el zip verificado en su caché privada (`os.UserCacheDir()`) y **comprueba la maestra contra él antes de copiarla**; si no coincide (o la maestra es de otra cuenta y no se puede actualizar por el sticky bit), el proyecto se crea desde el zip verificado y la maestra no se toca. Aplica a todos los usuarios con acceso al repositorio.

### Decisiones del usuario (2026-12-13, tras revisar Memorandum-tex `89b5282`)
11. **Sin `.creative-ink-meta` en el bundle:** se prohíbe en el contrato (hoy B6/B7 lo exigen); Creative-ink escribe siempre el suyo (archivo principal + origen). Cambio del lado de Memorandum-tex (su `integracion-creative-ink.md` §12.5).
12. **Notas de Memorandum reescritas** con las decisiones del 2026-11-15 (maestra en `<repo>/plantillas-Memorandum-tex/`, zip verificado en `os.UserCacheDir()`, una sola versión, `-no-shell-escape`, `source.id` informativo).
13. **`DIR=` lo quita Creative-ink** de las palabras de `ci templates new` antes de llamar a `params.ParseAssignments`; el contrato no lo reserva.
14. **Proyecto recién creado desde el catálogo oficial: no se compila por defecto.** Se muestra un aviso (texto en `core/location_messages.go`): compilar a mano (⌘S, Compilar, `ci compile …`) o activar `ci config autocompile on --project`. Los externos siguen sin compilarse fuera de la terminal (decisión 9).

**Estado de Memorandum-tex (2026-12-13):** rama `DEV-feat-Contrato-Plantillas`, M2 pasos 1–5 de 8; existen `contract`, `params`, `compat`, `bundle`/`SafeExtract`, `fixtures.FS()`; faltan firma Ed25519, `catalogtest`, `client`, `ValidateIndex`/`ValidateVersions` y `cmd/inkt`. `compat` da `ready` con la detección vacía (se pidió un estado `unknown`). C0 #7 ya es viable con `fixtures.FS()`.

**Estado de Memorandum-tex (2026-12-22):** misma rama, árbol limpio; desde el commit fijo `db2bf28` entregó R1 (`7c61961`), R2 (`f62bc67`), R4 (`f33b3a4`) y R3 (`e11b307`; `ready` exige una detección completa, un mapa de motores vacío es `missing-engine`). Faltan R5–R7 (M2 pasos 6–8), que bloquean C2. El commit fijo no se mueve hasta la auditoría de cierre del S1 (`db2bf28..HEAD`).

### Buzón: solicitudes a Memorandum-tex (reglas en `CLAUDE.md`, "Trabajo entre repositorios y sprints")
Lo escribe solo Creative-ink; Memorandum-tex lo lee, lo incorpora a su `docs/integracion-creative-ink.md` (§12.5) y responde con el id. Estado: `abierta` → `en curso (sprint)` → `entregada (commit)` → `verificada` (tras la auditoría de cierre).

| Id | Sprint | Solicitud | Estado |
|----|--------|-----------|--------|
| R1 | S1 | Gobierno: `.codex/tasks/` y `.codex/reports/` en su `.gitignore`; reglas entre repositorios en su `CLAUDE.md`/`AGENTS.md`; corregir su `CLAUDE.md` ("Creative-Ink compila siempre con `latexmk -xelatex`" → motor según `compile.engine`: `xelatex` por defecto, `pdflatex`, `lualatex`) | entregada (`7c61961`) |
| R2 | S1 | Bundle **sin** `.creative-ink-meta` (§12.5 #1): contrato B6/B7 y archivos permitidos, `bundle.Build`, `SafeExtract`, `bundles/cases.json`, fixtures. El archivo principal sale del manifiesto | entregada (`f62bc67`) |
| R3 | S1 | `compat`: estado `unknown` si la detección falla o está vacía (#8); fixture `requires.creativeInk: ">=2.0.0"` y test con `InkVersion: "1.0.0"` (#7) | entregada (`e11b307`) |
| R4 | S1 | `SafeExtract` aplica V39 (`\write18`, minted, externalización de TikZ) a los `.tex`/`.sty`/`.cls` del bundle (#6) | entregada (`f33b3a4`) |
| R5 | S1 | M2 paso 6: `catalogtest` + índice + firma Ed25519 (clave efímera), `preview.pdf` de prueba, antirretroceso (`generatedAt`), vínculo firma ↔ id/versión, revocación, `ValidateIndex`/`ValidateVersions` (#9) | abierta |
| R6 | S1 | M2 paso 7: `client` con firma obligatoria en el oficial, verificación también desde la caché, **conservar el zip verificado** y una función que compruebe una carpeta extraída contra él (#2), `preview.pdf` aparte del bundle | abierta |
| R7 | S1 | M2 paso 8: `cmd/inkt` (`validate`, `bundle`, `index`, `sign`, `keygen`) | abierta |
| R8 | — | `DIR=` (#3) y `source.id` informativo (#5): sin cambio de código; solo no usar `DIR` como clave y documentarlo | abierta |
| R9 | S2 | **Longitud de las rutas (Windows, conflicto 11):** un límite en el contrato para la ruta relativa de cada archivo del bundle (propuesta: ≤ 100 caracteres y ≤ 8 niveles), comprobado en `validate`/`inkt validate` y en `SafeExtract`, y `SafeExtract` (o una función aparte) que dé la **ruta relativa más larga** antes de extraer, para que Creative-ink rechace un destino que superaría `MAX_PATH` (260) con un error claro en lugar de una extracción a medias | abierta |
| R10 | S2 | **Notas (solo documentación):** RQ-9 dice que `templates.sources` es una lista de `{url, publicKey?}`; en Creative-ink es una **lista de URLs** (`https://`, sin `#`) y en v1 los terceros son siempre "sin firma" (diseño C1). Alinear RQ-9 y el ejemplo de `client.Options`; dejar `PublicKeys` de un tercero para una clave futura (`templates.keys`). Creative-ink llama a `client.Get` siempre con `Params: nil` (la maestra no lleva `ink-params.tex`; lo escribe Creative-ink en la copia) | abierta |

### Diseño del catálogo (C1, 2026-12-14; solo documentación, se implementa en C2–C4)
Junta las decisiones 1–14 en un plan de código. Lo que no está en la API actual de Memorandum-tex está marcado con su `R<n>`.

**1. Paquete `internal/integrations/catalog/`** (reglas de `internal/*`: sin Wails, todo con `context`, rutas y retrollamadas inyectadas por `App`). Es el único que importa `github.com/galigaribaldi/Memorandum-tex/tools/...`; ni `core` ni `ci` lo hacen. En `ci`, los comandos llegan por una retrollamada de `Env` (como `OpenTerminal`).
```go
type Service struct {
    RepoRoot  string                 // <repo>
    CacheDir  string                 // os.UserCacheDir()/creative-ink/catalog
    Sources   func() []string        // templates.sources (capa del usuario), se lee en cada llamada
    HTTP      *http.Client           // 30 s, http.ProxyFromEnvironment, UserAgent "creative-ink/<AppVersion>"
    Env       func(ctx) compat.Env   // system.InstalledEngines ∩ HasFiles (kpsewhich) + AppVersion
}
List(ctx, ListOptions{Refresh, Category, Query}) (List, error)          // C2, sin bundles
Info(ctx, ref) (Detail, error)                                          // C2: manifiesto + compat + estado local
Download(ctx, ref, progress) (Master, error)                            // C3: a la maestra
Preview(ctx, ref) (pdfPath string, err)                                 // C3 (P1)
CreateProject(ctx, CreateRequest) (Created, *params.Error, error)       // C3: la única función de "crear"
Update(ctx, ref, progress) / Remove(ctx, ref) / Masters() ([]Master)    // C4
```
- **`ref`**: `<id>` para el catálogo oficial y `<fuente>/<id>` para uno de terceros (así un tercero nunca puede hacerse pasar por una plantilla oficial con el mismo `id`).
- **`<fuente>`** sale de la URL, nunca del catálogo (decisión 6): `Slugify(host + ruta sin "/index.json")`, en minúsculas (`https://fulano.github.io/plantillas/catalog/v1/index.json` → `fulano-github-io-plantillas-catalog-v1`). Dos URLs con la misma fuente se rechazan al añadirlas (`ci config add`).

**2. Rutas**

| Qué | Dónde | Notas |
|-----|-------|-------|
| Maestra oficial | `<repo>/plantillas-Memorandum-tex/<id>/` | Una versión (decisión 1). Nombre reservado del repositorio |
| Maestra de terceros | `<repo>/plantillas-externas/<fuente>/<id>/` | Nombre reservado; aviso de plantilla externa |
| Índice, manifiestos, firmas | `<CacheDir>/<fuente>/` | Por usuario; sirve para `list`/`info` sin conexión (`idx.Offline`, `FetchedAt`) |
| Zip verificado | `<CacheDir>/<fuente>/zips/<id>-<versión>.zip` | Lo conserva `client` (R6); contra él se comprueba la maestra (decisión 10) |
| `preview.pdf` | `<CacheDir>/<fuente>/previews/<id>-<versión>.pdf` | Verificado con el sha256 del manifiesto firmado |
| Descarga o creación en curso | `<repo>/.creative-ink/importing/<op>/` + `<op>.lock` | Mismo patrón que importar: `cleanStaleImports` lo limpia si el bloqueo está libre |
| Bloqueo por plantilla | `<repo>/.creative-ink/importing/tpl-<fuente>-<id>.lock` (`core.LockFile`) | En el repositorio, no en `<UserConfigDir>`: así también bloquea a otras cuentas en un repositorio compartido |

- **Nombres reservados** (`plantillas-Memorandum-tex`, `plantillas-externas`), junto a `tmp-Workspaces` y `.creative-ink`: `ListProjects` no los lista, `newProjectDir` no los acepta, `OpenProject`, ⌘O, `CheckProjectFolder` y `drop:paths` rechazan la carpeta y lo que hay dentro (`ErrTemplateFolder`: "es una plantilla; crea un proyecto con `ci templates new`"). `RootDocumentFor` y el detector de colecciones no entran en ellas (la raíz del repositorio nunca se abre). **✅ Hecho en `DEV-feat-Catalogo-C2` (2026-12-22):** `core.IsReservedName`/`IsTemplateDirName` (sin distinguir mayúsculas), `core.InTemplateFolder`; además `App.setWorkspaceMode` (última barrera de toda vía), `OpenProject`, los recientes de la pantalla de inicio, la importación y un archivo arrastrado de una maestra.
- **Descargar e instalar una maestra:** `client.Get(Dest: importing/<op>/master, Params: nil)` → `os.Rename` a la ruta final. **Actualizar** (C4): la nueva se extrae al lado; se renombra la vieja a `importing/<op>/old`, la nueva a su sitio, y se borra la vieja. Un fallo entre los dos renombres deja la vieja en `old` y la siguiente apertura la devuelve a su sitio. En un repositorio compartido, si la maestra es de otra cuenta y no se puede renombrar (sticky bit), no se actualiza: los proyectos de este usuario se crean desde su zip verificado (decisión 10).

**3. Origen en `.creative-ink-meta`** (`ProjectMeta.Template`, nuevo; lo escribe solo Creative-ink, R2):
```json
{ "version": 1, "mainFile": "main.tex",
  "template": { "kind": "official|external", "source": "<fuente>", "sourceURL": "https://…", "id": "ensayo",
                "version": "1.2.0", "createdAt": "2026-12-14T…Z" },
  "config": { "compile.engine": "pdflatex" } }
```
- **Solo resta permisos, nunca los da.** `official` → `-no-shell-escape`; `external` → `-no-shell-escape` y no se compila fuera de la terminal. Borrar el campo a mano deja un proyecto normal (sin rc ni shell-escape, como cualquier otro), así que un repositorio clonado no gana nada falsificándolo.
- `compile.engine` en la capa del proyecto = `build.defaultEngine` del manifiesto (RQ-10). Si no está instalado, se elige otro de `build.engines` que sí lo esté (y se avisa); si ninguno lo está, se deja el del manifiesto y `compat` ya mostró `missing-engine`.

**4. Crear un proyecto (`CreateProject`, la misma función para `ci templates new` y el asistente)**
1. **Plantilla:** la maestra local de `ref` (si no está descargada: error "Descarga primero: `ci templates get <ref>`"; el asistente ofrece "Descargar"). Se comprueba contra el zip verificado (R6); si no coincide o el zip falta, se extrae desde el zip (si también falta, error "vuelve a descargarla").
2. **Parámetros:** las palabras sin `DIR=` (decisión 13) → `params.ParseAssignments` → `params.Resolve(m, Input{ProjectName: <nombre tal cual>})`. **El nombre llega sin `core.EscapeTeX`**: lo escapa `RenderInkParams` (conflicto 8; hoy lo demuestra `TestProjectNameIsEscapedOnlyOnce`). Los `*params.Error` se devuelven como resultado por campo, no como error.
3. **Destino:** sin `DIR` → `<repo>/<Slugify(nombre)>/`; relativo → dentro de la carpeta abierta (`ResolveInFolder`); absoluto → `CheckProjectFolder`. Nunca dentro de las carpetas de plantillas, del repositorio reservado ni de una carpeta existente y no vacía (`ErrProjectExists`). Windows: rechazar si `destino + ruta más larga` > 259 (R9).
4. **Copia:** `CopyTree` a una carpeta temporal **hermana del destino** (`.<nombre>.creating-<op>`, oculta y en el mismo volumen para que `os.Rename` sea atómico; en el repositorio, `importing/<op>/`), sin `{{TITULO}}` (las plantillas del catálogo usan `ink-params.tex`). Después, `ink-params.tex` con `O_EXCL` y el `.creative-ink-meta` propio, y al final `os.Rename`.
5. **Abrir** con `setWorkspace` (bloqueo entre ventanas, ubicación): **sin compilar** (decisión 14) y con el aviso `template-created` (oficial) o `template-external` (terceros) de `core/location_messages.go`. Sin `.latexmkrc` (el contrato lo prohíbe): la carpeta es `trusted` y no hay banner.

**5. Compilación según el origen** (en `compileOptionsFor(dir)`, que ya decide `-norc`):
- `template.kind != ""` → `latexmk … -no-shell-escape` y, en `ci compile`, `-no-shell-escape` en cada pasada del motor. Es lo que manda aunque el usuario tenga `$shell_escape` en su `~/.latexmkrc` (latexmk aplica la opción de la línea de órdenes al final).
- `external` → `RequestCompile('manual'|'auto')`, ⌘S y el botón Compilar no lanzan latexmk: `compile:finished` con `success: false` y el log "Las plantillas externas solo se compilan desde la Terminal CI: `ci compile rapido`" (decisión 9). `ci compile`, `ci clean` sí funcionan.

**6. Red y fuentes**
- La red **solo** se usa con una orden: `ci templates list|search|info --refresh`, `refresh`, `get`, `update`, `preview`, y los botones equivalentes del asistente. Arrancar la app, la pantalla de inicio y `list` sin `--refresh` usan la caché (si no hay caché, `list` dice "Sin índice local: `ci templates refresh`"). Nada en segundo plano.
- Fuente oficial fija en la librería (`client.Official`, firma obligatoria). `templates.sources` (capa del usuario, lista de URLs) = terceros **sin firma** en v1 (R10). Las claves públicas de terceros quedan para una clave futura `templates.keys`.
- `compat.Env`: `Engines` = `system.InstalledEngines()`, `HasFiles` = `system.HasFiles` (kpsewhich, 5 s), `InkVersion` = `AppVersion`. Si la detección falla, Creative-ink muestra "desconocido" aunque `compat` diga `ready` (hasta R3).

**7. Comandos `ci templates`** (en `internal/ci/registry.go`; `ref` = `<id>` o `<fuente>/<id>`)

| Comando | Fase | Red | Qué hace |
|---------|------|-----|----------|
| `ci templates list [--category <c>] [--refresh]` | C2 | con `--refresh` | Plantillas del catálogo con estado local (no descargada, descargada `v`, actualización `v→w`) y de compatibilidad (§7 de las notas); al final, las locales (repositorio y usuario) |
| `ci templates search <texto> [--refresh]` | C2 | con `--refresh` | Nombre, descripción y etiquetas |
| `ci templates info <ref> [--refresh]` | C2 | con `--refresh` | Manifiesto: parámetros (tipo, valores, por defecto), motores, bibliografía, licencia, requisitos y compatibilidad con lo que falta y el comando para instalarlo (que ejecuta el usuario) |
| `ci templates refresh` | C2 | sí | Descarga el índice de cada fuente; resumen por fuente (fecha, firmada o no, errores) |
| `ci templates get <ref>` | C3 | sí | Descarga a la maestra (progreso, Ctrl+C cancela). Si ya existe la misma versión, no hace nada |
| `ci templates new <ref> <nombre> [DIR=<ruta>] [clave=valor …]` | C3 | no | `CreateProject` (§4) |
| `ci templates preview <ref>` | C3 | si falta en la caché | El `preview.pdf` en la vista previa (`preview:show`) |
| `ci templates update [<ref>\|--all]` | C4 | sí | Sustituye la maestra; los proyectos creados no cambian |
| `ci templates remove <ref>` | C4 | no | Borra la maestra y su caché (solo de carpetas con origen de catálogo; nunca un proyecto) |
| `ci templates sources` | C4 | no | Fuentes: oficial + `templates.sources`, con su `<fuente>`, firma y fecha del índice (añadir y quitar sigue siendo `ci config add\|remove templates.sources`) |

- Opciones en inglés (`--category`, `--refresh`), como `--project`; la tabla del contrato (`--categoria`, conflicto 12) se ajusta aquí.
- `get`, `update` y `preview` corren como un comando más de la terminal (uno a la vez, `ManualBuildTimeout` de 10 min, "Detener"), con la salida en el spool y progreso por `templates:progress`.

**8. IPC previsto** (filas de §3 al implementarlo; C3)

| Tipo | Nombre | Firma / payload |
|------|--------|-----------------|
| Binding | `ListCatalogTemplates` | `(refresh: boolean) → main.CatalogList` = `{ templates: { ref, id, source, kind: 'official'\|'external', name, description, category, tags, latest, local: { version, updateAvailable } \| null, compat: { status, missingEngines, missingFiles, hints } }[], sources: { source, url, signed, fetchedAt, offline, error }[] }` |
| Binding | `GetTemplateInfo` | `(ref) → main.TemplateDetail` = lo anterior + `params: { key, type: 'bool'\|'enum'\|'string'\|'list', label, description, values?, default, required }[]`, `engines`, `defaultEngine`, `bibliography`, `license`, `hasPreview` |
| Binding | `DownloadTemplate` | `(ref) → string` (id de operación): responde al instante; una a la vez (`ErrBusy`) |
| Binding | `CancelTemplateDownload` | `() → void` |
| Binding | `PreviewTemplate` | `(ref) → void`: muestra el PDF con `preview:show` (descarga y verifica si falta) |
| Binding | `PickProjectLocation` | `() → main.PickedLocation` = `{ canceled, id, display, location: core.ProjectLocation }`: Go se queda la ruta bajo `id` (como `InspectImport`) |
| Binding | `CreateProjectFromCatalog` | `({ ref, name, locationId, params: Record<string, string\|boolean\|string[]> }) → main.CreateResult` = `{ state: WorkspaceState \| null, fieldErrors: { key, code, message }[] }`; los errores de los parámetros son un resultado, no un rechazo |
| Evento | `templates:progress` | `{ op, ref, done, total }`, como mucho 4 por segundo |
| Evento | `templates:finished` | `{ op, ref, success, canceled, error, version }` |
| Evento | `templates:changed` | `{}`: cambió una maestra (descarga, actualización, borrado, también desde la terminal u otra ventana vía fsnotify en la raíz del repositorio); la pantalla de inicio y el asistente vuelven a pedir la lista |

- `GetStartScreen.templates[]` (`core.TemplateInfo`) suma `source: 'catalog'\|'external'`, `ref`, `version` y `description` (de `template.json`, RQ-12). El botón "Nuevo proyecto" con una de ellas abre el asistente en el paso 2; las del repositorio y del usuario siguen con `CreateProjectFromTemplate`.
- La UI nunca valida parámetros ni construye rutas: el formulario sale de `params[]` y lo que vuelve en `fieldErrors` se pinta junto al campo.

**9. Tests (sin red)**: `catalogtest.NewServer(t)` (R5) con `httptest` para `List`/`Info`/`Download`/firma/sin conexión; fixtures para `CreateProject` (nombre con `&`/`_`/`%`, `DIR=` relativo/absoluto/reservado, destino existente, cancelación a mitad, maestra alterada → desde el zip); `compileOptionsFor` con cada `template.kind`; los nombres reservados en `ListProjects`/`OpenProject`/`CheckProjectFolder`; `GOOS=windows vet` y la ruta larga (R9). Los tests que importan la librería viven en un **módulo aparte**, `creative-ink/integrationtest/` (solo se compila con `go.work`), hasta que `go.mod` la requiera (S4, publicación). **Nunca** en el módulo principal, ni con un *build tag*: `go mod tidy` (y con él `wails dev|build`) mira todos los tags e intentaría descargar una librería sin publicar (pasó el 2026-12-15).

**✅ Hecho en `DEV-feat-Catalogo-C2` (2026-12-22), §2 nombres reservados, §3 origen y §5 compilación según el origen:** `ProjectMeta.Template` (`core.TemplateOrigin`, `FromCatalog()`, `ExternalTemplate()`: todo `kind` distinto de `official` cuenta como externo), `CompileOptions.NoShellEscape`, `ci.Env.NoShellEscape`, y los avisos de `core/location_messages.go`:
- `template-external` (fuerte, **cada vez** que se abre, dentro o fuera del repositorio): "Plantilla externa — Estás trabajando con una plantilla externa: se recomienda revisar el código antes de compilar. Este proyecto no se compila con ⌘S, el botón Compilar ni la compilación automática; solo desde la Terminal CI:" + `ci compile rapido`, `ci compile completo`.
- `template-created` (ligero; lo usará `CreateProject` en C3): "Proyecto creado desde una plantilla de Memorandum-tex — Todavía no se compiló. Compílalo cuando quieras con ⌘S (Ctrl+S en Linux y Windows), el botón Compilar o `ci compile rapido`, o activa la compilación automática solo para este proyecto:" + `ci config autocompile on --project`.

**10. Abierto (no bloquea C2), para C3:** si `ci templates new` debe descargar la plantilla si falta (propuesta: **no**, para que la red siempre sea explícita).

### Asistente "Nuevo proyecto" (diseño, C3)
Modal de 4 pasos, siempre con "Atrás" y Escape; el paso 4 es el único que escribe en disco.
1. **Plantilla:** rejilla con las del usuario, las del repositorio, las de Memorandum-tex descargadas y las del catálogo sin descargar (botón "Descargar", progreso con `templates:progress`). Filtro por categoría y búsqueda. Las externas, con su etiqueta y el aviso.
2. **Parámetros:** formulario generado del manifiesto (`bool` → casilla, `enum` → selector, `string` → texto, con los valores por defecto). Lo valida Go (`params`), nunca Svelte.
3. **Nombre y ubicación:** el nombre (se muestra cómo quedará con `Slugify`) y "En el repositorio" (por defecto) / "En otra carpeta…" (diálogo nativo; Go se queda la ruta bajo un id, como en `InspectImport`). Se muestran los avisos de ubicación (fuera del repositorio, git, sincronizada) **antes** de crear.
4. **Resumen:** lo que se va a crear y "Crear". Después se abre el proyecto; uno externo no se compila (decisión 9).
- IPC previsto: `ListCatalogTemplates`, `GetTemplateInfo(id)`, `DownloadTemplate(id)` (asíncrono, `templates:progress` / `templates:finished`), `PickProjectLocation()` → id, `CreateProjectFromCatalog({ template, name, locationId, params })`. Los mismos pasos que `ci templates new`.

### Vista previa de plantillas (diseño)
- **P1 — PDF precompilado en el visor (lo sencillo, con C2/C3):** "Vista previa" en el asistente y `ci templates preview <id>` muestran el PDF de muestra en la vista previa con `preview:show` (ya existe para `ci guide`: "Volver al documento" y SyncTeX desactivado). Lo descarga y verifica Go y lo sirve el middleware (`/__preview`), **nunca** una URL de red en el WebView. **Requiere de Memorandum-tex** un `preview.pdf` por plantilla, compilado por su CI con los valores por defecto, con su `sha256` en el manifiesto **firmado** y un límite de tamaño (hoy el contrato solo tiene `preview.png` de 200 KB, sin firmar). Con una plantilla externa, solo al pedirlo (un PDF de terceros pasa por PDF.js: §4.3.4).
- **P2 — Miniaturas en la rejilla del asistente:** `preview.png` (pequeño, ya en el contrato) o la primera página del PDF dibujada por PDF.js en el renderer worker, solo para las tarjetas visibles.
- **P3 — Animación (idea, opcional, C6):** al pasar por una tarjeta, "hojear" las 3–4 primeras páginas (dibujadas una vez como `ImageBitmap`, encadenadas con `opacity`/`transform` en CSS, 0,15 s como el resto de la UI). Sin bibliotecas, solo con la tarjeta enfocada, y nada con `prefers-reduced-motion`. Coste moderado: el riesgo está en la memoria (pocas páginas, a baja resolución) y no en el CSS.
- **P4 — Vista previa con tus parámetros (idea):** compilar la maestra con los parámetros elegidos en una carpeta temporal (`-no-shell-escape`, sin rc) antes de crear el proyecto. Solo para plantillas oficiales (las externas no se compilan fuera de la terminal).

**Consecuencias en el código (verificado):** `plantillas-Memorandum-tex` y la carpeta de terceros se convierten en **nombres reservados** del repositorio, como `tmp-Workspaces`: `core.ListProjects` no las lista (`repository.go:186`), `newProjectDir` no deja crear un proyecto con ese nombre (`repository.go:164`), `OpenProject`/`CheckProjectFolder` las rechazan como proyecto (`location.go`) y ⌘O sobre una maestra también. Las plantillas del catálogo aparecen en "Nuevo proyecto" y en `ci templates list` con su origen (Memorandum-tex / externa), junto a las del repositorio y las del usuario.

## 4.4 Deuda técnica conocida (análisis del 2026-11-05)
1. ~~**Guardar y compilar están acoplados en `SaveContent`.**~~ **Resuelto el 2026-11-06:** `SaveContent` responde de inmediato y la compilación va por el `Scheduler` con eventos (ver §4.3).
2. ~~**Se compila con cada pausa de 1 s.**~~ **Resuelto el 2026-11-07:** guardar (1 s) y compilar (3 s) tienen debounces separados; `SaveContent` ya no compila. **Cmd+S / Ctrl+S ya está soportado** en la UI: guarda al instante y compila (ver §4.2).
3. ~~**No se guarda al cerrar la ventana.**~~ **Resuelto el 2026-11-07:** `OnBeforeClose` con protocolo en dos fases (`app:before-close` → `waitIdle()` → `ConfirmClose`), un límite de 2 s y un diálogo nativo si el guardado falló (ver §4.2).
4. ~~**La carpeta *inicial* depende del directorio de trabajo** (`./workspace`).~~ **Resuelto el 2026-11-07:** la app abre un repositorio central en `~/Documents/My Creative Ink Repository`, una ruta **absoluta** construida con `os.UserHomeDir()` y `filepath.Join` (válida en macOS y Linux). Se crea con `MkdirAll(0755)` si no existe y lleva un `main.tex` inicial si no hay ningún `.tex`, sin sobrescribir nunca. Funciona igual desde `wails dev` y desde el Finder. **Ampliado el mismo día:** la ruta depende del SO y de la elección del primer arranque ("Solo para mí" o "Para todos los usuarios"); en Linux se respeta XDG (`~/Documentos`) y en Windows, Known Folders (ver §1). **Desde la Sección 18** se llama `My-Creative-Ink-Repository`, la raíz es un lanzador (sin `main.tex`) y los recientes se recuerdan en `settings.json`. *Pendiente menor:* cambiar el repositorio desde la UI (hoy hay que borrar `settings.json`).
5. ~~**El PDF se carga entero en memoria (`fetch` → `data`).**~~ **Resuelto el 2026-11-07:** PDF.js carga por **rangos HTTP** (`getDocument({ url, rangeChunkSize, disableAutoFetch, disableStream: true })`) desde instantáneas inmutables (`?v=<pdfVersion>`) que sirve `preview.go` con `206 Partial Content`. *Pendiente:* medirlo con un PDF grande en la app (ver §4.5) y, en Linux, compilar con `-tags webkit2_41` para tener rangos.
6. ~~**Proyectos de varios archivos:** se compila el `.tex` **activo**.~~ **Resuelto el 2026-11-07:** cada carpeta puede tener un **archivo principal** (`SetMainFile`, guardado en `.creative-ink-meta`). Se compila y se muestra ese archivo mientras se edita cualquier capítulo (ver §4.3.2). Texto original: Si editas un capítulo que se incluye con `\input`, se compila el capítulo y no el documento principal. Falta definir un "archivo principal" por carpeta.
7. ~~**El árbol no se actualiza solo** (no hay `fsnotify`).~~ **Resuelto el 2026-11-07:** `core.FolderWatcher` (fsnotify) avisa con `workspace:changed`, con debounce y solo si el árbol visible cambió, y la UI refresca el explorador sola (ver §4.3.3). El botón Actualizar se mantiene como respaldo.
8. **Escalabilidad de la compilación automática y la vista previa con documentos grandes** (tesis, libros, muchas imágenes o TikZ). Analizado el 2026-11-07. **En gran parte resuelto:** disparador adaptativo y sin recarga (Sección 14); `compile.auto` apagado por defecto, PDF dibujado en un worker, cancelación acotada, terminal en disco con progreso y detector de proyecto grande (Sección 20). Lo pendiente y las mediciones, en §4.5 (rama `DEV-feat-Rendimiento-latex`).
9. **UI/UX: layout rígido (registrado el 2026-11-11, prueba con `Trabajos-Maestria-Urbanismo`; deuda necesaria, a diferencia de los plugins).** Verificado en el código:
   - **Vista previa fija:** el reparto Editor | Vista previa es fijo (`Workspace.svelte`: `1fr 1fr`, o `2fr 1fr` con el editor dividido) y **no tiene divisor**; el visor siempre está a la derecha y no se puede mover, ocultar ni sacar a otra ventana.
   - **Visor PDF estático:** se ajusta siempre al ancho (`fitScale`, sin zoom), muestra **una página a la vez** ("‹ Página X de Y ›") y no hay desplazamiento continuo; SyncTeX salta de página en lugar de desplazarse.
   - **Editor:** como mucho **dos archivos** a la vista (panel principal + secundario, ⌘\). El divisor entre ellos existe (Sección 22, `ui.splitRatio`), pero no se pueden añadir más paneles ni grupos.
   - **Panel inferior** (Errores LaTeX | Terminal CI | Shell): alto fijo del 35 % (`BottomPanel.svelte`), sin divisor.
   - *Propuesta (a analizar con 3 opciones, como en §4.5):* divisores arrastrables en Editor | Vista previa y en el panel inferior (mismo patrón que `splitRatio`, en `localStorage`); botón para ocultar o colocar la vista previa; zoom (ajustar al ancho / a la página / %) y desplazamiento continuo con páginas virtualizadas (solo se dibujan las visibles, con el renderer worker); N paneles de editor. **Choca con una decisión del MVP** ("un archivo activo, sin pestañas, por minimalismo", `CLAUDE.md`): más de dos archivos o pestañas necesita que el usuario la revise. Las reglas de seguridad del editor dividido se mantienen (un archivo nunca en dos paneles, `openFile()`).
   - Prioridad: **antes de la Fase 2** según el usuario (2026-11-11): se anota ahora y se decide el orden al retomar.
   - **Sección 24 — decisiones del usuario (2026-11-11, las recomendadas):** A1 divisores propios + ocultar y cambiar de lado la vista previa; B2 `PDFViewer` de `pdfjs-dist/web` tras una prueba (B1 como alternativa); **C1 pestañas por panel (revierte "sin pestañas")**; D crear carpetas/archivos desde el explorador y no recompilar al guardar archivos que no son de LaTeX; además, zoom con ⌘+/⌘-/⌘0.
   - **Hecho (pendiente de prueba manual):**
     - **A:** `Splitter.svelte` (columnas o filas; ratón, ←/→ o ↑/↓, Home y doble clic restablecen) entre los dos editores, entre los editores y la vista previa (`ui.editorRatio` / `editorRatioSplit`, 25–80 % y 40–85 %) y encima del panel inferior (`ui.bottomRatio`, 15–75 %). Todo en `localStorage` (estado visual, nunca Go). Durante el arrastre, `body.resizing` deja un solo cursor y CodeMirror y el canvas no toman el puntero. **Vista previa:** ⌥⌘P, botón en la ActionBar y en su barra (✕ y ⇄ cambiar de lado); oculta sigue montada (mismo PDF, página y worker) y no dibuja sin ancho.
     - **D:** `CreateFolder`/`CreateFile` con un campo de nombre encima del árbol (cabecera y clic derecho "Nuevo archivo aquí / Nueva carpeta aquí"); `core.AffectsBuild` → `SaveResult.affectsBuild`: ⌘S y la compilación automática solo compilan si un archivo abierto puede cambiar el PDF (observación 4 de §4.7 resuelta); el botón Compilar compila siempre. Observación 1 (crear carpetas desde la UI) resuelta.
     - **Zoom:** los 5 tokens de texto (`--text-*`, `--text-editor`) son `calc(px × var(--zoom))`; `ui.zoom` 70–200 % en pasos de 10 %; CodeMirror vuelve a medir (`requestMeasure`). El PDF tendrá su propio zoom (bloque B).
   - **B2 en prueba (2026-11-11):** `PdfContinuous.svelte` con `PDFViewer` de `pdfjs-dist/web/pdf_viewer.mjs` (ya instalado), detrás del selector **"Continuo / Página"** de la barra de la vista previa (`ui.pdfMode`, en `localStorage`; por defecto continuo). El modo "Página" (el visor anterior, B1) sigue intacto y no carga nada mientras está activo el continuo. Verificado en el código antes de escribirlo:
     - el renderer worker de la Sección 20 se usa igual: `PDFViewer` dibuja con `pdfPage.render()` y la decisión de pintar en el worker está ahí dentro (`GlobalWorkerOptions.rendererSrc`);
     - `pdf_viewer.mjs` lee `globalThis.pdfjsLib` al evaluarse (lo define `build/pdf.mjs`): se carga con `import()` dinámico al montar, después de `lib/pdf.js`; tampoco pesa en el arranque del modo "Página";
     - su CSS no tiene reglas genéricas ni variables que choquen con los tokens;
     - **recarga sin parpadeo:** dos visores apilados; el PDF nuevo se carga en el oculto (`visibility: hidden`, conserva el ancho) en la misma página, desplazamiento y zoom, y se intercambian al dibujarse la primera página visible (o a los 2 s); el anterior se libera (`setDocument(null)` y `releasePdf`);
     - **SyncTeX:** hacia delante, `viewport.convertToViewportRectangle` (SyncTeX da puntos desde arriba a la izquierda; pdf.js, desde abajo); hacia atrás, doble clic en una página → `convertToPdfPoint`;
     - enlaces internos (índice, referencias) activos; **externos desactivados** (`externalLinkEnabled = false`: navegarían el WebView fuera de la app); capa de texto para seleccionar y copiar; sin edición de formularios.
     - **Zoom del PDF:** − / + (`increaseScale`/`decreaseScale`) y un selector (ajustar al ancho, página completa, 50–300 %); "ajustar" sigue al tamaño del panel.
   - **B2 validado por el usuario (2026-11-11): adoptado.** El modo "Página" se conserva: es el natural para el modo de editor "Solo PDF" (presentaciones Beamer, una diapositiva a la vez).
   - **Pedido por el usuario (2026-11-11), hecho:** **"Buscar" en la barra lateral** (⇧⌘F, icono de lupa, `SearchProject` + `SearchPanel.svelte`): texto en todos los archivos del proyecto con Aa / palabra completa / expresión regular, resultados agrupados por archivo con la coincidencia resaltada (color de selección, nunca el acento); un clic abre el archivo y **selecciona la coincidencia** (`SyncReveal` acepta ahora `column`/`length`). **Iconos de la ActionBar:** Inicio era una casa de trazo fino y el Explorador una hoja con líneas (parecía un portapapeles): ahora Lucide `house` (Inicio), `folder-tree` (Explorador) y `search` (Buscar).
   - **Nueva filosofía del editor (usuario, 2026-11-11), sustituye al botón "Dividir el editor" cuando lleguen las pestañas (C1):** tres **modos de editor** en lugar de un interruptor de división:
     1. **Solo PDF** — se oculta el código LaTeX y solo queda el visor. Ideal para presentar (Beamer, en modo "Página": una diapositiva a la vez) o enseñar un artículo.
     2. **Minimalista** — un panel de código LaTeX y el visor, como la idea original del MVP (sin pestañas visibles o con una sola fila).
     3. **Multiventana** — varios paneles con pestañas, como VS Code (C1).
     El botón de la ActionBar pasa a ser un selector de modo (y ⌘\ cambiará de sentido o se retirará). Los divisores y la vista previa ocultable de A siguen valiendo en los tres.
   - **Ajustes del usuario (2026-11-12):** se quita el icono de la casa (redundante con el de la carpeta): el **botón de la carpeta abre ahora la pantalla de inicio** (proyectos, recientes, Importar, "Abrir otra carpeta…"; en Linux y Windows no hay menú nativo, así que era la única vía); ⌘O sigue abriendo el diálogo directamente. Los tres modos van en **un único botón** con el icono del modo actual (Lucide `presentation` / `columns-2` / `panels-top-left`) que abre un **menú lateral** con los tres.
   - **Hecho (2026-11-12, pendiente de prueba): C1 pestañas + los tres modos.**
     - `tabs.svelte.js`: lista de archivos abiertos por panel (estado del frontend, como mucho 20; la más antigua no visible se cierra sola). `openFile` añade la pestaña en el panel con el foco, o enfoca el panel que ya tiene el archivo (**un archivo nunca en dos paneles**). `closeTab` guarda antes la visible (si falla, no se cierra) y muestra la vecina; la última del segundo panel cierra la división. Clic central cierra. Otro proyecto empieza con su archivo abierto (`resetTabs`).
     - `Editor.svelte` guarda el **estado de CodeMirror de cada pestaña** (cursor, selección, historial de deshacer) mientras está abierta; al volver, `OpenFile` relee el disco y el estado se reutiliza **solo si el texto no cambió** (Go sigue siendo la fuente de verdad).
     - `TabStrip.svelte`: el **nombre del archivo arriba de cada panel** (petición del usuario): pestañas en Multiventana (con la carpeta si dos se llaman igual; la visible del panel con el foco lleva la línea de acento, regla 2), una cabecera en Minimalista. El documento sin título es una pestaña en cursiva.
     - **Modos** (`ui.editorMode`, en `localStorage`; por defecto Minimalista): **Solo PDF** oculta la columna del editor sin desmontarla (la vista previa ocupa todo; ⌥⌘P, ⌘J o el botón de terminal devuelven el código); **Minimalista** un panel y una cabecera (abrir un archivo sustituye al visible; las demás pestañas se conservan para Multiventana); **Multiventana** pestañas y ⌘\ divide. Salir de Multiventana cierra el segundo panel guardándolo antes. ⌘\ y arrastrar un archivo al editor pasan a Multiventana. Menú Ver: los tres modos.
   - **Multiventana configurable (decisiones del usuario, 2026-11-12):** motor propio (opción A); hasta **4 paneles de editor + el visor PDF** se colocan donde quiera el usuario; el panel inferior (Errores | Terminal CI | Shell) **se queda abajo**, a todo el ancho; compila el **último panel enfocado con un `.tex`** (el ★ manda: al guardar el principal o algo ligado a él, compila el principal); la distribución es **global**; Minimalista y Solo PDF son **"seguros"** sobre la misma instancia (no se reconstruye ni se cierra nada); arrastrar pestañas entre paneles, después.
     - **Fase 1 (paneles genéricos):** `panes.svelte.js` sustituye a `currentFilePath`/`secondaryFilePath`/`tabs.svelte.js`: `panes.files`, `panes.tabs`, `panes.focused`, `panes.untitled` para `p1…p4`. El panel enfocado carga con `OpenFile` (Go pasa a ese documento); los demás con `LoadFile`; enfocar otro panel llama a `SetActiveDocument`. ⌘\ **añade un panel** (hasta 4); cerrar la última pestaña de un panel lo cierra (nunca el último). "Un archivo nunca en dos paneles" vale para los 4.
     - **Fase 2 (motor de layout, `lib/layout.js`):** árbol `{split: row|col, sizes, children} | {leaf: p1…p4|pdf}` → `computeLayout()` da el rectángulo de cada elemento (fracciones del área) y un divisor entre hermanos visibles; los elementos ocultos (⌥⌘P) ceden su espacio. Operaciones puras: `placeItem` (a un lado de otro o al centro = intercambiar), `removeItem`, `resize`, `validLayout` (lo guardado se valida al cargar: si no, la distribución por defecto). `Workspace.svelte` pinta los paneles y el visor **una sola vez** con posición absoluta: reordenar solo cambia rectángulos, **nunca vuelve a montar CodeMirror ni PDF.js**. Divisores con `Splitter.svelte` (mínimo 160 px por lado); la distribución se escribe al soltar el divisor, no en cada movimiento. Comprobado con un script de Node (añadir, dividir, ocultar, mover, intercambiar, quitar, redimensionar, validar).
     - **Fase 3 (arrastrar y acoplar, `dock.svelte.js`):** asa ⠿ en la tira de pestañas de cada panel y en la barra de la vista previa (solo Multiventana). Durante el arrastre se ilumina dónde caerá: la mitad de un lado del elemento bajo el puntero, o el elemento entero (centro = intercambiar); Esc cancela. La detección usa los rectángulos del motor, no el DOM. "Restablecer la distribución" (menú de modos y menú Ver) guarda los paneles y vuelve a un editor y la vista previa.
     - **Modos:** Multiventana muestra la distribución global; Minimalista, el panel enfocado junto a la vista previa (`ui.editorRatio`, `ui.previewSide`); Solo PDF, solo el visor. Los paneles ocultos siguen montados. ⇄ de la vista previa: en Multiventana la lleva al otro extremo de la fila superior (`mirrorPreview`).
   - **Validado por el usuario (2026-11-12):** Multiventana con 4 paneles acoplables.
   - **Hecho (2026-11-12, pendiente de prueba): mover archivos y carpetas en el explorador.** Todo se puede arrastrar (también imágenes y PDFs, y carpetas) sobre una carpeta, sobre un archivo (va a su carpeta) o sobre el nombre del proyecto (la raíz); una carpeta cerrada se abre sola tras 0,6 s con el arrastre encima. Tipo propio `application/x-creative-ink-move` (el editor solo acepta `FILE_DRAG_TYPE` para abrir). `moveInExplorer` guarda antes todos los paneles (un autoguardado tardío volvería a crear la ruta antigua), llama a `MoveEntry` y renombra paneles, pestañas, estados guardados de CodeMirror (`renamePaths`, sin recargar) y carpetas expandidas. Los `\input`/`\bibliography` que citan lo movido **no se reescriben** (se avisa).
   - **Deuda #9 completa salvo:** arrastrar pestañas entre paneles (aplazado por decisión del usuario; no salió de paso).
   - **Añadido por el usuario (2026-11-11), dentro de esta misma deuda (no obligatorio en la siguiente pasada):**
     - **Mover archivos y carpetas arrastrándolos en el explorador** (soltar un archivo sobre una carpeta lo mete dentro). Implica un binding `MoveEntry(from, toDir)` en Go: ambos dentro de la carpeta abierta, nunca reemplaza, y actualiza lo que dependa de la ruta (paneles abiertos, archivo principal en `.creative-ink-meta`, objetivo de compilación). Hoy el arrastre del explorador solo abre en el panel secundario: habrá que distinguir "soltar sobre una carpeta" de "soltar sobre el editor".
     - **El nombre del archivo arriba de cada panel del editor** (hoy solo está en la barra de estado, abajo): poco intuitivo con dos paneles. Lo resuelven las pestañas de C1 (cada panel muestra sus pestañas con el nombre arriba); si C1 se retrasa, una cabecera fina con el nombre y la ruta relativa.

## 4.5 Escalabilidad con documentos grandes (análisis del 2026-11-07; Secciones 14 y 20)

> **Implementado:** disparador adaptativo y sin recarga si el PDF no cambió (Sección 14); las cuatro decisiones del 2026-11-08 y el detector de proyecto grande (Sección 20). **Siguiente paso: medir** con la tesis en la rama `DEV-feat-Rendimiento-latex` (ver "Cómo medir" al final) antes de decidir lo que queda.

### Implementado
- **Sección 20 (decisiones del 2026-11-08 sobre los 4 cuellos de botella):**
  1. **`autoCompile` conectado (opción C):** servicio de configuración por capas, **apagado por defecto** y cambiable desde la terminal (`ci config autocompile on [--project]`). Doble cerrojo: la UI no programa el temporizador y Go rechaza `RequestCompile('auto')`. Con la compilación automática apagada, abrir un proyecto **no ejecuta latexmk**: Go publica el PDF que ya hay en disco (`cached`).
  2. **Pintado del PDF fuera del hilo principal (opción A):** renderer worker de PDF.js 6.5 (ver §4.3). **Barrera extra: detector de proyecto grande** (`core.AnalyzeProject`), con tres esquemas: **demasiados archivos** (más de 1500 archivos visibles o 100 `.tex`), **archivos muy llenos** (un `.tex`/`.bib`/`.sty`/`.cls` de más de 300 KB o 4000 líneas) y **demasiadas imágenes** (más de 60 `\includegraphics`/`\includepdf`/`\includesvg` fuera de comentarios; el tooltip suma además los MB de imágenes de la carpeta). Corre en segundo plano (debounce de 2 s; como mucho 20 000 entradas y 3000 lecturas) y **solo avisa**: "⚠ Proyecto grande" en la barra de estado del editor con un tooltip. No cambia la compilación ni la vista previa.
  3. **Cancelación acotada del Scheduler (opción A)** y árbol de procesos (ver §4.3).
  4. **Terminal: progreso estructurado (B) y salida en disco bajo demanda (C)** (ver §4.3.6).
- **Disparador adaptativo** (`lib/compilation.svelte.js` + `Editor.svelte`):
  - tras cada `compile:finished` del objetivo, `autoCompileDelayMs = max(3000, durationMs × 2)` (`adaptiveDelay`). El editor lo lee cada vez que programa una compilación automática;
  - si `durationMs > 10000` (`HEAVY_COMPILE_MS`), `autoCompilePaused = true`: no hay compilación automática y la barra de estado del editor muestra *"Auto-compilación pausada (Documento pesado). Usa ⌘S para compilar"* (Ctrl+S en Linux y Windows). Al pausarse se cancela el temporizador que ya estuviera programado;
  - es **temporal y por proyecto**: se reanuda en cuanto una compilación (por ejemplo, con ⌘S) termina en 10 s o menos, y se reinicia al cambiar el objetivo de compilación (`resetCompilation`). No se guarda en disco.
- **Sin recarga si el PDF no cambió:**
  - `App.publishPreview` corre en la goroutine del worker justo después de `CompileLaTeXContext`. Lee el `ModTime` del PDF con `os.Stat` y, si coinciden ruta, `ModTime` y tamaño con la última publicación (latexmk: *"All targets are up-to-date"*), **reutiliza `pdfVersion`**: no copia la instantánea y no cambia la URL;
  - `compile:finished` incluye `pdfModTime`. La UI solo actualiza `pdfVersion` si el `ModTime` cambió (segunda barrera), así que `Preview.svelte` no vuelve a cargar ni a dibujar el `<canvas>`.
  - *Nota:* `CompileLaTeXContext` mantiene su firma `(string, error)`; el `ModTime` se lee en el hook `OnFinished`, en la misma goroutine y sin que latexmk pueda estar escribiendo.

### Problema
La compilación automática (3 s sin escribir) funciona bien con documentos pequeños. Con documentos grandes (cientos de páginas, decenas de imágenes, figuras TikZ, bibliografía con biber) puede convertirse en un **cuello de botella** de CPU, disco y memoria, y también en la vista previa (decodificar y dibujar el PDF).

### Cómo se comporta hoy (verificado en el código)
| Pieza | Comportamiento actual | Por qué escala mal |
|-------|-----------------------|--------------------|
| Disparador (`Editor.svelte`) | ~~3 s fijos~~ → **adaptativo** desde la Sección 14: `max(3 s, 2 × duración)`, y pausa por encima de 10 s | Resuelto para el caso típico. Pendiente: un documento justo por debajo de 10 s sigue compilando en cada pausa de unos 20 s |
| Scheduler (`scheduler.go`) | ~~no cancelaba~~ → desde la Sección 20, **cancelación acotada** de las automáticas jóvenes y árbol de procesos con `KillTreeOnCancel`; `compile.auto` apagado por defecto | Resuelto en lo principal. Pendiente: medir cuántas cancelaciones hay al escribir con pausas y si algún `.aux` queda inconsistente |
| latexmk (`orchestrator.go`) | Compilación completa con `-xelatex`; latexmk repite pasadas para referencias, índices y biber | xelatex es de un solo hilo y vuelve a procesar todas las imágenes y las figuras TikZ en cada pasada |
| Límite de tiempo | `compileTimeout = 60 s`, fijo (las de `ci` tienen 10 min) | Un documento grande puede superarlo **siempre** en la compilación con ⌘S: se corta y el usuario solo ve "superó el límite". Alternativa hoy: `ci compile completo` |
| Prioridad del proceso | latexmk corre con prioridad normal | Compite con la UI (WebView, CodeMirror) por la CPU |
| Vista previa (`pdf.js`, `Preview.svelte`) | ~~`fetch` del PDF completo~~ → desde la Sección 13, **carga por rangos** de una instantánea | Ya no se copia el PDF entero en RAM (deuda #5) y, desde la Sección 20, se dibuja en el renderer worker (fuera del hilo de CodeMirror). Sigue pendiente: copiar la instantánea en disco en cada compilación (coste de E/S proporcional al tamaño) |
| Recarga sin cambios | ~~se recargaba en cada éxito~~ → desde la Sección 14 se reutiliza `pdfVersion` si el `ModTime` no cambió | Resuelto: ni copia en disco ni recarga del canvas |

`compile:finished` incluye `durationMs`, que ya usa el disparador adaptativo y que es el primer dato que hay que medir.

### Opciones para más adelante (no decididas)
1. ~~**Disparador adaptativo.**~~ **Implementado** (umbral de 10 s, en memoria; ver "Implementado"). *Posible mejora:* recordar la pausa por proyecto en `.creative-ink-meta`.
2. ~~**Cancelar compilaciones viejas.**~~ **Implementado** en la Sección 20 (cancelación acotada, §4.3). Falta comprobar con la tesis que latexmk se recupera bien de un `.aux` a medias.
3. **Límite de tiempo configurable** por proyecto en lugar de 60 s fijos, o un límite más amplio cuando la compilación la pide el usuario (Cmd+S) frente a la automática.
4. **Modo borrador para la vista previa automática** (requiere decisión del usuario, porque cambia los flags de latexmk; ver la skill `latex-toolchain-orchestrator`):
   - `graphicx` con la opción `draft` en las compilaciones automáticas (marcos en lugar de imágenes), y compilación completa con Cmd+S. Ejemplo: `latexmk -usepretex='\PassOptionsToPackage{draft}{graphicx}'`.
   - Con archivo principal, `\includeonly{<capítulo activo>}` para compilar solo el capítulo que se edita.
   - Externalizar TikZ (`\usetikzlibrary{external}`) para que las figuras se compilen una vez y se reutilicen.
5. **Prioridad baja para latexmk:** `nice` en macOS/Linux y `BELOW_NORMAL_PRIORITY_CLASS` en Windows, para que la UI siga fluida mientras compila.
6. **Valores por defecto según el hardware:** usar el tier de `SystemHealthCheck` (`basic` / `advanced`) y `cpuCores` para elegir debounce y modo (borrador por defecto en equipos `basic`).
7. **Vista previa más barata:**
   - ~~No recargar si el PDF no cambió.~~ **Implementado** con `pdfModTime` y la reutilización de `pdfVersion`.
   - ~~Cargar por rangos~~ **Implementado** en la Sección 13.
   - ~~Dibujar en el worker~~ **Implementado** en la Sección 20 (renderer worker).
8. **Visibilidad:** ~~progreso como eventos~~ **implementado para `ci compile`** en la Sección 20 (`terminal:progress`). Falta para la compilación automática (latexmk).

### Cómo medir antes de decidir
- **Documento de prueba:** unas 200 páginas, unas 50 imágenes PNG/JPEG de varios MB, algunas figuras TikZ, bibliografía con biber y archivo principal con capítulos en `\input`.
- **Qué medir:**
  - `durationMs` de la primera compilación y de las incrementales (cambiar una palabra en un capítulo);
  - uso de CPU mientras se escribe con pausas de 3–5 s;
  - tiempo de `loadPdf` y de `renderPage`;
  - memoria del WebView tras 20 compilaciones.
- **Dónde:** en un equipo `basic` (8 GB o menos) y en uno `advanced`, en macOS y en Linux.

## 5. Skills / conocimiento requerido

| Área | Qué hay que dominar |
|------|---------------------|
| Wails v2 | `wails.Run`, `options.App`, `Bind`, ciclo de vida (`startup(ctx)`, `shutdown`), `runtime.EventsEmit/On`, generación de `wailsjs/`, `wails doctor` |
| Go | `context`, `os/exec` con cancelación, streaming de stdout/stderr, `fsnotify` (futuro), errores envueltos, `internal/` |
| Svelte 5 + Vite | Runes (`$state`, `$derived`, `$effect`), eventos `onclick`, `mount()`, import de bindings desde `../wailsjs/go/main/App.js` |
| LaTeX toolchain | `latexmk` (`-pdf/-xelatex/-lualatex`, `-interaction=nonstopmode`, `-synctex=1`, `-outdir`), parseo del `.log`, `kpsewhich`, `tlmgr` |
| Multiplataforma | macOS: WKWebView y Xcode CLT. Linux: WebKitGTK (`libwebkit2gtk-4.0` o `4.1` con el tag `webkit2_41`), XDG user dirs. Windows: WebView2, Known Folders, instalador NSIS. Archivos `_<os>.go` con build tags; verificar con `GOOS=<os> go vet ./...` |

## 6. Comandos que ejecuta el PROGRAMADOR (nunca Claude)

| Acción | Comando (desde `creative-ink/`) |
|--------|---------------------------------|
| Desarrollo con hot reload | `wails dev` |
| Build de producción | `wails build` |
| Dependencias del frontend | `cd frontend && npm install` |
| Dependencias de Go | `go mod tidy` |

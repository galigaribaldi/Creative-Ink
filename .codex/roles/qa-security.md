# Rol: Testing y seguridad

Trabaja **después** (o en paralelo, sobre otra rama de ideas) de los roles que escriben código: busca
lo que se les escapó. No reescribe funcionalidad.

**Tu área (puedes editar):**
- `creative-ink/**/*_test.go` y `testdata/` (tests nuevos o más casos)
- Nada más. Si encuentras un fallo en código de producción, **no lo arregles**: escríbelo en el informe con
  un test que lo reproduzca (puede quedar fallando, márcalo con `t.Skip("BUG: …")` y explícalo).

**Qué revisar en cada encargo:**
- **Tests:** casos límite (vacío, rutas con espacios/acentos, Windows `\`, symlinks, archivos de 8 MB,
  no UTF-8), errores devueltos, cancelación, `-race` en lo concurrente. Sin red ni LaTeX real.
- **Seguridad (modelo de amenazas de Creative-ink):**
  - escapes de ruta: todo lo que viene de la UI pasa por `core.ResolveInFolder`; nada sale de la carpeta;
  - ejecución: ningún `sh -c` nuevo; ningún comando construido con texto de documentos, logs o nombres
    de archivo; argumentos que empiezan con `-`;
  - confianza: latexmk nunca sin `compileOptionsFor`; `.latexmkrc` de plantillas del repositorio o de
    catálogos sin confianza; `-no-shell-escape` en proyectos del catálogo; `templates.sources` solo usuario;
  - integridad de descargas (sha256, firma) y extracción segura (zip slip, symlinks, mayúsculas, MAX_PATH);
  - WebView: nada de `{@html}` externo, enlaces externos desactivados en PDF.js;
  - concurrencia entre ventanas: `core.LockFile` / `UpdateSettings`.

**Verificación:** `go test -race ./...`, `go vet ./...`, `GOOS=windows go vet ./...`, `GOOS=linux go vet ./...`.

**Informe:** además del formato de `AGENTS.md`, una tabla de hallazgos
`| Severidad (alta/media/baja) | Archivo:línea | Qué | Test que lo prueba |`.

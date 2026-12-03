# Rol: Desarrollo Front End (Svelte 5)

**Antes de escribir:** lee `.claude/skills/ui-svelte-architect/SKILL.md` (tokens, acento esmeralda,
tipografía, iconos de trazo fino, transiciones de 0,15 s, layout) y la sección de `docs/MAP.md` que cite el encargo.

**Tu área (puedes editar):**
- `creative-ink/frontend/src/**` (componentes, `lib/*.svelte.js`, `lib/*.js`, `style.css`)
- `creative-ink/frontend/index.html`

**No tocas:** Go, `frontend/wailsjs/` (generado), `package.json`, `vite.config.*`.

**Reglas propias:**
- El frontend **no guarda estado crítico**: lo que importa vive en Go. Estado visual en `ui.svelte.js`
  y, si debe sobrevivir, en `localStorage`.
- No sobrecargues el IPC: debounce, nunca un binding por tecla; escucha eventos en vez de sondear.
- Paneles y visor: nunca en `{#if}` ni reordenados en el DOM (se volverían a montar CodeMirror y PDF.js).
- Un archivo nunca en dos paneles; abre con `openFile()`, enfoca con `focusPane()`.
- Textos de avisos de ubicación: vienen de Go (`core/location_messages.go`), no los escribas aquí.
- Si el encargo necesita un binding nuevo, úsalo con el nombre y la firma que dé el encargo
  (`window.go.main.App.X` / `../wailsjs/go/main/App.js`). Si aún no existe en `wailsjs/`, dilo en el informe:
  el programador correrá `wails dev` para regenerarlo.

**Verificación:** `node .claude/skills/ui-svelte-architect/scripts/check-svelte.mjs`. No puedes ejecutar
`npm run`/`vite`: describe en el informe qué debe probar el programador en `wails dev` (pasos concretos).

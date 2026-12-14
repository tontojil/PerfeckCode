# Cómo trabajar en este repo (léeme en otro chat)

Instrucciones para seguir mejorando PerfeckCode en cualquier sesión nueva.

## 0. Ramas: main es producción, develop es desarrollo

> **Acceso al repo:** el repositorio es de su dueño (`tontojil`); las contribuciones desde esta cuenta tienen permiso de push pero **no** de administración. Por eso los secretos de Actions (`OCR_LLM_*`) y la rama por defecto de GitHub dependen del dueño/admin y no se gestionan desde este flujo. Nada de eso bloquea el trabajo: las PR van explícitamente a `develop` y la revisión OCR quedó **informativa** (`continue-on-error` + presupuesto acotado en `ocr-review.yml`), así que una caída del proveedor LLM no pone el job en rojo ni bloquea merges; los gates deterministas de `ci-verify.yml` siguen siendo los obligatorios.

- `main` es la producción final y el punto de restauración: no se trabaja directo ahí.
- `develop` es la rama de desarrollo. Toda PR de feature va a `develop`.
- Flujo: `feature/<nombre>` -> PR a `develop` -> release: PR `develop` -> `main` (con tag).
- Nunca `--no-verify`, nunca push directo a `main`. Commits: Conventional Commits, sin huella de IA.

## 1. Dónde vive cada cosa

- Esta carpeta (`PerfeckCode/`) es la fuente de verdad. Se edita aquí.
- El binario Go `perfeckcode` (cmd/perfeckcode/main.go) instala desde `internal/assets/`, embebido con go:embed, igual que gentle-ai. Esa es la única fuente instalable: ya no existen las copias `opencode/`, `opencode-v1/`, `opencode-v2/`, `claude-agents/` ni `skills/` en la raíz.
- `internal/assets/opencode/v1/` es opencode actual (primario `tonto-jil`). `internal/assets/opencode/v2/` es OpenCode 2.0 (primario `perfeck`, `cli.json`, `themes/`, `plugins/`; sus `tests/` son de bun y no se embeben).
- `internal/assets/claude/` guarda agentes, comandos, hooks, reglas, plantillas, estilos y scripts para Claude Code; `internal/assets/skills/` las skills.
- El catálogo destino vive en `internal/catalog/catalog.go` y el contrato de conteos en `contracts/manifest.json` (un test de Go verifica que ambos coincidan con el embed).
- Lo instalado vive en `~/.config/opencode/` (opencode) y `~/.claude/` (Claude Code + skills).

## 2. Reglas de edición

- Lea el archivo con Read antes de editar. Cambios chicos, nunca rewrites.
- Español neutro, habla normal y neutra, sin modismos. Tildes y ñ sí, comillas ASCII rectas.
- `color:` en frontmatter solo hexadecimal entre comillas (`"#ff0000"`), nunca nombres (`red` falla el esquema).
- Rutas Windows completas (`C:/Users/.../...`), nunca `~` en archivos instalables. Skills se leen con Read, no existe herramienta `skill`.
- Wrappers en `internal/assets/opencode/v1/agents/` y `.../v2/agents/` siguen el patrón: `description` ES+EN, `mode: subagent`, puntos 1-3, `Usted`.

## 3. Al crear skills o agentes

- Skill: carpeta `internal/assets/skills/<nombre>/SKILL.md` con frontmatter `name` + `description` con tildes y triggers entre paréntesis.
- Agente: base completa en `internal/assets/claude/agents/<nombre>.md` con frontmatter **Claude Code real** (`name` == archivo, `description`, `tools` derivadas de los permisos del agente, Read/Grep/Glob base + Edit/Write/Bash/WebFetch/WebSearch/Skill según permiso, y `skills` precargadas desde su sección "## Skills"; el modelo hereda el de la sesión) + wrapper en `internal/assets/opencode/v1/agents/<nombre>.md` y `internal/assets/opencode/v2/agents/<nombre>.md` con frontmatter opencode (`mode`/`permission`). Tras editar la base: regenerar Codex/Antigravity con `node internal/assets/codex/tools/gen-agents.mjs`.
- Registrar: fila en `internal/assets/skill-registry.md` + total, fila con ejemplo en los `AGENTS.md` de cada perfil, y conteos en `README.md` + `contracts/manifest.json` + `catalog.Expected`.

## 4. Igualar instalado

- V1 su PC: `perfeckcode install --version v1`. En Windows puede usar `.\install.ps1`, que descarga el binario del release y delega en `perfeckcode install` (compila solo con `-FromSource`); el perfil V2 se elige con `-V2` y la version del release con `-Version vX.Y.Z`. Historia: `-Version V1|V2` elegía el perfil; el shim de compatibilidad de `install.ps1` aún lo acepta con un aviso, pero no lo use. Respalda con `.backup-*`, nunca toca `settings.json`.
- V2 otras personas: `perfeckcode install --version v2`.
- Para volver atrás: `perfeckcode uninstall` (mueve a `.uninstall-*` reversible; `--delete` borra).

## 5. Verificar antes de decir listo

```powershell
go test ./...; go vet ./...                       # binario y catálogo
perfeckcode verify                                # conteos del embed
powershell -ExecutionPolicy Bypass -File internal/assets/claude/scripts/doctor.ps1
cd internal/assets/opencode/v2; bun install --frozen-lockfile; bun test tests   # perfil V2 (en Linux/WSL para los asserts POSIX)
(Get-ChildItem .\internal\assets\opencode\v1\agents).Count   # = instalado en ~/.config/opencode/agents
(Get-ChildItem .\internal\assets\claude\agents).Count        # = instalado en ~/.claude/agents
opencode agent list                               # exit 0, sin errores
```

- Hashes repo vs instalado iguales (`Get-FileHash`).
- No haga commit salvo que se lo pidan (otra ventana los hace).

## 6. Revisión con agentes

- Cambios chicos: 2-3 agentes relacionados, 3 pasadas, solo lectura.
- Cambios grandes: los 34 agentes, 3-5 pasadas, respuesta breve (máx 8-12 líneas cada uno).
- Aplique solo lo mejor, sincronice y vuelva a verificar.

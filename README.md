# PerfeckCode

Configuración para opencode y Claude Code: agentes especialistas, skills por tarea y reglas de verificación, con respuestas en español neutro.

## Tabla de contenido

- [Qué es](#qué-es)
- [Por qué existe](#por-qué-existe)
- [Demo de uso](#demo-de-uso)
- [Qué incluye](#qué-incluye)
- [Instalación](#instalación)
  - [Requisitos](#requisitos)
  - [Windows (PowerShell)](#windows-powershell)
  - [macOS / Linux (Bash)](#macos--linux-bash)
  - [Después de instalar](#después-de-instalar)
  - [Solución de problemas](#solución-de-problemas)
- [Instalar y actualizar](#instalar-y-actualizar)
- [Servidores MCP: encendido bajo demanda](#servidores-mcp-encendido-bajo-demanda)
- [Revisión de código reforzada con OCR](#revisión-de-código-reforzada-con-ocr)
- [Estructura del repositorio](#estructura-del-repositorio)
- [Seguridad](#seguridad)
- [FAQ](#faq)
- [Contribuir](#contribuir)
- [Licencia](#licencia)

## Qué es

PerfeckCode convierte su asistente de programación (opencode o Claude Code) en un equipo de trabajo definido: en lugar de un chat que parte de cero en cada sesión, usted obtiene especialistas a los que llama por nombre, habilidades que se activan según la tarea y reglas que exigen evidencia antes de declarar algo como terminado.

Usted describe el objetivo en lenguaje normal y el sistema deriva al especialista que corresponde, con sus reglas y herramientas ya cargadas. Usted revisa el resultado, no el proceso.

PerfeckCode se distribuye como un binario Go (`perfeckcode`), organizado como gentle-ai: el contenido instalable vive una sola vez en `internal/assets/` y va embebido con `go:embed`. La raíz conserva dos excepciones a esa regla, ambas necesarias y verificadas: `.antigravity-plugin/` lleva copias byte a byte de `internal/assets/antigravity/` porque el canal de plugins de Antigravity solo resuelve rutas dentro del directorio del plugin, y `.claude-plugin/plugin.json` enumera a mano los 34 agentes para el marketplace de Claude Code. `internal/catalog/manifests_test.go` compara esos espejos contra el embed, así que una divergencia rompe el test en lugar de aparecer en silencio. Mantiene dos perfiles según la versión de opencode: **V1 es opencode actual** (primario `tonto-jil`, en `internal/assets/opencode/v1/`) y **V2 es OpenCode 2.0** (primario `perfeck`, en `internal/assets/opencode/v2/`). Ambos comparten agentes, skills y reglas; lo que cambia es el formato de configuración y el nombre del primario. El modelo de ramas es el de producción/desarrollo: `main` es producción final (punto de restauración) y las PR de feature van a `develop`.

## Por qué existe

Los asistentes de IA olvidan decisiones entre sesiones, no siguen las convenciones del proyecto y obligan a repetir contexto. PerfeckCode aporta tres elementos:

- Memoria de trabajo: el árbol completo de skills (base y contrib; conteos en `contracts/manifest.json`) con criterios por área (backend, frontend, móvil, documentos, datos, marco legal/tributario Chile, DevOps, testing, seguridad, anti-IA, delegación Gemini, evaluación de valor y ejecución con subagentes).
- Oficios definidos: 34 agentes por perfil de opencode en `internal/assets/opencode/v1/agents` y `internal/assets/opencode/v2/agents` (33 especialistas con @ más el primario), y 34 agentes en Claude Code (`internal/assets/claude/agents`), cada uno con ámbito y formato de salida propios.
- Disciplina: verificar con comandos recién ejecutados antes de decir "listo", commits atómicos con Conventional Commits y prohibición de secretos en el código.

El resultado es menos repetición, menos errores evitables y menos tokens gastados.

## Demo de uso

Ejemplo real con el depurador. Usted escribe:

```text
@depurador La API responde 500 en /api/login con un usuario válido
```

El agente `depurador` captura el error, reproduce el caso, aisla la causa raíz y propone el cambio mínimo. Respuesta esperada (formato resumido):

```text
## Root Cause
La migración agregó la columna email sin valor por defecto y las filas existentes quedaron en NULL.

## Evidence
- File:line donde se origina el fallo: src/auth/login.ts:42
- Estado que provoca el fallo: user.email es null
- Por qué funcionaba antes: la columna no existía y el código no la leía

## Reproduction
curl -X POST http://localhost:3000/api/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"test@test.com","password":"test"}'

## Fix
old_string: WHERE id = ? (sin control de NULL)
new_string: control explícito de NULL más backfill de la columna

## Regression Test
Test que falla sin el fix y pasa con él: login con fila anterior a la migración.

## Prevention
Verificación previa de migración y consistencia de datos antes del despliegue.
```

El detalle del flujo (capturar, reproducir, aislar, probar, corregir) está definido en `internal/assets/claude/agents/depurador.md` y en los wrappers de opencode `internal/assets/opencode/v1/agents/depurador.md` y `internal/assets/opencode/v2/agents/depurador.md`.

## Qué incluye

| Parte | Contenido |
|---|---|
| Binario `perfeckcode` | CLI en Go (`cmd/perfeckcode`, `internal/`): `install`, `doctor`/`verify`, `uninstall`, `upgrade`, `backups`. Assets embebidos con `go:embed` desde `internal/assets/`; `install.ps1`/`install.sh` solo lo compilan y delegan |
| 34 agentes por perfil opencode | 33 especialistas con @ más el primario (V1 `tonto-jil`, V2 `perfeck`), en `internal/assets/opencode/v1/agents` y `internal/assets/opencode/v2/agents`. Incluye `@orquestador-gemini` para delegar a Antigravity |
| 34 agentes en Claude Code | Mismos 34 especialistas en `internal/assets/claude/agents/` |
| Codex | `~/.codex/AGENTS.md` global + 34 agentes custom TOML en `~/.codex/agents/` (generados desde los agentes fuente por `codex/tools/gen-agents.mjs`) + skills en `~/.codex/skills/` + `config.toml` MCP solo si no existe |
| Antigravity (agy) | Root compartido de Antigravity (por defecto `~/.gemini/config/`; el instalador lo resuelve con `--antigravity-dir`, `$ANTIGRAVITY_CONFIG_DIR` o el directorio legado `~/.gemini/antigravity-cli` si ya existe): 2 rules always-on (`perfeckcode-core`, `perfeckcode-delegacion`), 34 agentes MD en `agents/`, skills en `skills/` y `mcp_config.json` solo si no existe |
| Skills base y contrib (conteo en `contracts/manifest.json`) | Backend, frontend, React/Next.js, Postgres, Zod, móvil, documentos universitarios/DOCX, dataviz, normativa Chile, DevOps, testing, seguridad, anti-IA, delegación Gemini (`delega-gemini`), evaluación de valor (`test-value`), simplificación de código (`simplify-codebase`) y ejecución con subagentes (`desarrollo-con-subagentes`) |
| Comandos en opencode | 6 comandos por perfil (`internal/assets/opencode/v1/commands`, `internal/assets/opencode/v2/commands`): `/verify`, `/ralph` y los 4 de equipo (`/equipo-programacion`, `/equipo-informes`, `/equipo-negocios`, `/equipo-sistemas`) |
| Servidores MCP | 5 definidos en `opencode.jsonc` con encendido bajo demanda: `context7` siempre activo; `fetch`, `playwright` y `go-docs` apagados; `packet-tracer` solo para agentes de infraestructura. Ver [Servidores MCP](#servidores-mcp-encendido-bajo-demanda) |
| Revisión de código (OCR) | Open Code Review (`ocr`) como primera pasada rápida sobre diffs; complementa a `@revisor-codigo` en V1 (opencode actual) y al `subagent revisor-codigo` en V2 (OpenCode 2.0). Reglas del proyecto en `.opencodereview/rule.json` |
| Comandos en Claude Code | 4 comandos en `internal/assets/claude/commands/` (`code-review`, `security-scan`, `plan`, `model-route`) |
| Reglas | Estilo de código, flujo git, testing, seguridad y anti-filtracion de secretos en `internal/assets/claude/rules/` |
| Plantillas SDD | 11 plantillas de especificación en `internal/assets/claude/templates/`: las 7 SDD originales más la puerta de ambigüedad (`sdd-ambiguedad`), el estado acumulado (`sdd-estado`), la continuación de sesión (`sdd-continuar`) y el mapa de verificación por tarea (`sdd-mapa-verificación`) |
| Estilo | Español neutro, directo, primero código |

Cada agente y cada skill es un archivo Markdown que usted puede leer y ajustar.

## Instalación

### Requisitos

| Requisito | Windows | macOS / Linux |
|---|---|---|
| opencode o Claude Code | Instalado y en el PATH | Instalado y en el PATH |
| Git | `winget install Git.Git` | Preinstalado o `brew install git` |
| Open Code Review (`ocr`) (opcional) | `npm.cmd i -g @alibaba-group/open-code-review` | `npm i -g @alibaba-group/open-code-review` |
| Python 3 (opcional, hooks) | `winget install Python.Python.3` | `brew install python` o su gestor de paquetes |
| PowerShell 5.1+ / Bash | Incluido en Windows | Incluido |

Nada de la ruta de instalación necesita Node.js: instalar y usar PerfeckCode no lo requiere. Node 18+ es un requisito solo para contribuir, donde se usa para regenerar los agentes de Codex y Antigravity con `node internal/assets/codex/tools/gen-agents.mjs` tras editar un agente fuente (los tests del perfil V2 corren con `bun`), y para instalar el `ocr` opcional con npm.

Python 3 es opcional: solo lo usan los hooks que lo necesitan (`handoff-session-start.py`). Si falta el intérprete, el instalador degrada solo esos hooks con un aviso y termina igual en exit 0; no aborta la instalación.

### Windows (PowerShell)

```powershell
git clone https://github.com/tontojil/PerfeckCode.git
cd PerfeckCode
powershell -ExecutionPolicy Bypass -File .\install.ps1
```

Si Windows bloquea el script, esa línea lo permite solo para esta ejecución, sin cambiar nada permanente.

Por defecto se instala la configuración V1 (opencode actual). Para la configuración V2 (OpenCode 2.0), use `install.ps1 -V2` (`-Version` ya no elige el perfil, sino la versión del release); ver `internal/assets/opencode/v2/README.md`.

Con el binario ya compilado (desde Releases o `go build -o perfeckcode ./cmd/perfeckcode`):

```bash
perfeckcode install --version v1   # o --version v2; --antigravity-dir DIR cambia el destino de Antigravity
perfeckcode install --merge-hooks  # añade los 6 hooks a un settings.json YA existente (opt-in; nunca lo sobrescribe)
perfeckcode doctor --installed     # verifica lo embebido, lo instalado y el wiring de hooks
perfeckcode uninstall              # reversible a .uninstall-<fecha>; --delete borra
```

`install`, `doctor` y `uninstall` aceptan el mismo `--antigravity-dir DIR` (junto a `--home`, `--opencode-dir` y `--codex-dir`), de modo que uninstall retira exactamente lo que install escribió.

### macOS / Linux (Bash)

```bash
git clone https://github.com/tontojil/PerfeckCode.git
cd PerfeckCode
chmod +x install.sh
./install.sh
```

Para V2 (OpenCode 2.0): `./install.sh --v2`.

### Después de instalar

1. El instalador respalda su configuración previa con fecha y hora. Su `settings.json` existente nunca se sobrescribe.
2. Si es primera vez, complete sus claves de proveedor en `~/.claude/settings.json` guiándose por `settings.template.json`.
3. El settings generado declara los 6 hooks con la ruta real resuelta por el instalador. El hook que necesita Python (`handoff-session-start.py`) se renderiza con el intérprete encontrado (`python3`, `python` o `py -3`); si no hay ninguno, ese hook se omite con aviso y el resto queda igual.
4. Reinicie opencode o Claude Code.
5. Pruebe con `@depurador hola` (debe responder el depurador).
6. Con Tab cambie al primario `tonto jil` (agente primario con acceso total a herramientas y tono en español neutro).

### Solución de problemas

- **No se reconoce `@depurador`**: no reinició la aplicación después de instalar. Ciérrela y ábrala de nuevo.
- **Windows bloquea `install.ps1`**: use la línea con `-ExecutionPolicy Bypass` tal cual.
- **`./install.sh: permiso denegado`**: ejecute `chmod +x install.sh` primero.
- **Quiere volver atrás**: elimine las carpetas instaladas y renombre los respaldos `.backup-<fecha>` quitándoles el sufijo.
- **`doctor` avisa que falta el intérprete de Python**: los hooks que lo necesitan quedaron fuera del settings generado por diseño (el install no aborta). Instale Python 3 y siga la remediación que indica `doctor`; su `settings.json` existente nunca se sobrescribe.
- **`fetch`, `playwright` o `go-docs` no aparecen**: están apagados por diseño (encendido bajo demanda). Cambie `enabled` a `true` en `~/.config/opencode/opencode.jsonc` y reinicie. Ver [Servidores MCP](#servidores-mcp-encendido-bajo-demanda).
- **Packet Tracer no está en el agente primario**: es intencional, para no gastar contexto en sesiones normales. Pida la topología vía `@ingeniero-linux` o `@ingeniero-windows`; ellos sí cargan esas herramientas.

## Instalar y actualizar

| Necesita | Vía | Documento |
|---|---|---|
| Instalar el binario `perfeckcode` desde un release | `curl` en macOS/Linux, PowerShell en Windows, el tap Homebrew (`brew install tontojil/perfeckcode/perfeckcode`) o `--from-source` si prefiere compilar | [docs/instalacion.md](docs/instalacion.md) |
| Actualizar un binario ya instalado | `perfeckcode upgrade` (descarga, verifica SHA-256 y reemplaza en forma atómica) | [docs/actualizacion.md](docs/actualizacion.md) |
| Qué se integró de Ponytail, EGM y Caveman (y qué se rechazó, y por qué) | Evaluación honesta de herramientas de terceros | [docs/evaluacion-herramientas.md](docs/evaluacion-herramientas.md) |

Los artefactos de release se verifican por suma SHA-256 contra `checksums.txt`; **no están firmados criptográficamente** (checksum y attestation cubren garantías distintas: integridad y procedencia). Hay dos releases publicados. El vigente es `v0.1.1`; no cambia el binario, porque los assets embebidos de `internal/assets/` son idénticos entre ambas etiquetas, y lo que agrega es trabajo de gobernanza del repositorio: el `AGENTS.md` de la raíz reescrito como instrucciones de trabajo, los manifiestos de plugin (`.claude-plugin/`, `.antigravity-plugin/`) verificados por test, un nuevo `SECURITY.md` y una única fuente para la versión del release (`contracts/manifest.json`). El detalle está en `CHANGELOG.md` y en `odd/tasks/gobernanza-raiz.md`. El anterior, `v0.1.0`, fue el primero y se ejercitó de punta a punta con `install.sh` e `install.ps1` (descarga, verificación SHA-256 contra `checksums.txt` e instalación en `~/.local/bin` y `%LOCALAPPDATA%\PerfeckCode\bin`); el binario instalado reportó `perfeckcode 0.1.0`, y su attestation de provenance fue verificada con `gh attestation verify` y liga los artefactos al workflow de release de este repositorio en el commit `f965107`.

`perfeckcode upgrade` usa ese mismo release para actualizar el binario en marcha (ver [docs/actualizacion.md](docs/actualizacion.md)).

La fórmula Homebrew está publicada en el tap [`tontojil/homebrew-perfeckcode`](https://github.com/tontojil/homebrew-perfeckcode) (su versión y sus digests siguen al último release y se verifican contra el `checksums.txt` correspondiente): se instala con `brew install tontojil/perfeckcode/perfeckcode`, y después `perfeckcode install` aplica los assets a los clientes.

## Servidores MCP: encendido bajo demanda

opencode carga la configuración una sola vez al arrancar: no existe un encendido "al usar" dentro de la sesión. Por eso la política es apagar lo que no se usa: un servidor desconectado ni siquiera arranca su proceso, y las herramientas de un agente sin permiso no se envían al modelo, así que tampoco gastan contexto.

| Servidor | Estado por defecto | Motivo |
|---|---|---|
| `context7` | Encendido siempre | Remoto, sin proceso local. Sus definiciones son baratas y se usan en cualquier sesión. |
| `fetch` | Apagado | Redundante con la herramienta `webfetch` nativa de opencode. |
| `playwright` | Apagado | Pesado (Node + navegador). Encender solo para tareas E2E o web. |
| `go-docs` | Apagado | Solo sirve para documentación de Go. |
| `packet-tracer` | Encendido, pero sin cargar en el primario | El servidor conecta, pero sus herramientas llegan solo a 6 agentes de infraestructura (`ingeniero-windows`, `ingeniero-linux`, `ingeniero-despliegue`, `ingeniero-observabilidad`, `ingeniero-rendimiento`, `ingeniero-calidad-qa`). Pida las topologías vía uno de ellos. |

Para usar un MCP apagado: cambie `"enabled": false` a `"enabled": true` en `~/.config/opencode/opencode.jsonc` y reinicie opencode. Las entradas de herramientas por agente ya quedan listas en el bloque `agent`, así que basta con encender el servidor.

Donde vive la verdad:

- Lo que opencode carga de verdad es `~/.config/opencode/opencode.jsonc` y los agentes instalados en `~/.config/opencode/agents/`.
- Fuente única: todo lo instalable vive en `internal/assets/` y el binario lo embebe con `go:embed` (estilo gentle-ai). Los únicos espejos (`.antigravity-plugin/` y `.claude-plugin/`) no pueden divergir en silencio: `catalog` mapea fuente -> destino, `contracts/manifest.json` fija los conteos y `internal/catalog/manifests_test.go` verifica espejos y conteos contra el embed, de modo que una divergencia rompe el test.
- Al reinstalar, el instalador respalda lo anterior con `.backup-<fecha>` antes de copiar, y nunca sobrescribe `settings.json`.
- En V2 la misma política se expresa con `disabled: true|false` dentro de `mcp.servers`, en vez de `enabled` (ver `internal/assets/opencode/v2/README.md`).

## Revisión de código reforzada con OCR

[Open Code Review](https://open-codereview.ai) (`ocr`, de Alibaba, licencia Apache-2.0) revisa diffs de Git con un modelo a elección y devuelve comentarios anclados a la línea. Se usa como primera pasada antes del juicio profundo del agente revisor: es más barato (cerca de un noveno de los tokens que pedirle la revisión completa a un agente general) y más consistente, porque la selección de archivos, las reglas y la posición de cada comentario las resuelve código determinista, no el prompt.

- Revisar cambios locales: `ocr review` (con `--from main` para una rama, `--commit <hash>` para un commit, `--preview` para listar sin llamar al modelo; `ocr scan --path <dir>` audita sin diff).
- Complemento, no reemplazo: OCR encuentra una fracción de los defectos reales (en su benchmark, alrededor de 1 de cada 5 en el mejor caso), así que "0 hallazgos" nunca es aprobación de merge. El juicio final sigue en `@revisor-codigo` (V1, opencode actual) o en el `subagent revisor-codigo` (V2, OpenCode 2.0).
- Modo delegado: con opencode en ambas versiones, `ocr` puede delegar la ejecución en el agente anfitrión usando tu propia suscripción, sin API key adicional para OCR; el gasto igual cuenta contra tu cuota.
- Reglas del proyecto: `.opencodereview/rule.json` en la raíz suma reglas propias (`merge_system_rule: true`) sobre los instaladores, los hooks y la configuración, sin perder la cobertura interna.

## Estructura del repositorio

```text
PerfeckCode/
├── cmd/perfeckcode/        # main.go mínimo (patrón gentle-ai): delega en internal/app
├── internal/
│   ├── app/                # despacho de comandos: install, doctor, verify, uninstall, upgrade, backups
│   ├── assets/             # ÚNICA fuente instalable, embebida con go:embed
│   │   ├── claude/         # agentes, comandos, hooks, rules (common + raíz), templates, output-styles, scripts
│   │   ├── codex/          # AGENTS.md global, agents/*.toml generados, config.toml MCP, tools/gen-agents.mjs
│   │   ├── antigravity/    # rules always-on, agentes MD generados, mcp_config.json
│   │   ├── opencode/v1/    # V1 = opencode actual (primario tonto-jil): agentes, comandos, AGENTS.md, opencode.jsonc
│   │   ├── opencode/v2/    # V2 = OpenCode 2.0 (primario perfeck): cli.json, temas, plugins; tests/ de bun NO embebidos
│   │   ├── skills/         # skills base y contrib/ (contrato: contracts/manifest.json)
│   │   ├── skill-registry.md
│   │   └── settings.template.json
│   ├── catalog/            # mapeo declarativo fuente -> destino + ExpectedCounts
│   ├── installer/          # install con respaldo .backup-*; settings.json jamás se sobrescribe
│   ├── doctor/             # verify de conteos del embed e instalación
│   ├── finding/            # schema, dedup, scoring y votación de hallazgos
│   ├── uninstall/          # retiro reversible a .uninstall-* (o --delete)
│   └── upgrade/            # actualización del binario desde GitHub Releases
├── contracts/              # manifest.json: contrato de conteos (lo verifica catalog_test.go)
├── evals/                  # evals de enrutamiento de skills (skills-routing.json, validado en CI)
├── odd/                    # tareas ODD del repositorio: specs y log por unidad de trabajo
├── packaging/              # fórmula Homebrew del tap tontojil/homebrew-perfeckcode (perfeckcode.rb)
├── .claude-plugin/         # manifiesto de plugin y marketplace para Claude Code (rutas y conteos verificados por test)
├── .antigravity-plugin/    # plugin de Antigravity: copias byte a byte de internal/assets/antigravity/ (sincronía verificada por test)
├── docs/                   # 16 documentos + decisions/ (ADR): índice completo en docs/README.md
├── .github/workflows/      # ci.yml (Go+bun) y ci-verify.yml (sintaxis/reglas, sin IA), ocr-review.yml
├── .opencodereview/        # Reglas OCR del proyecto (rule.json)
├── .goreleaser.yaml        # releases del binario perfeckcode
├── CONTRIBUTING.md         # cómo contribuir: feature -> develop -> main
├── AI_POLICY.md            # política de contribuciones asistidas por IA
├── CLAUDE.md               # symlink a AGENTS.md (instrucciones del repo)
├── install.ps1             # wrapper Windows: compila el binario y ejecuta install (-V2 elige el perfil; -Version elige la versión del release)
├── install.sh              # wrapper macOS/Linux (bash install.sh [--v2])
└── LICENSE                 # MIT
```

Ramas: `main` es producción final y punto de restauración; `develop` es desarrollo. Toda PR de feature va a `develop`; a `main` solo llega el merge de release `develop` -> `main` (ver `docs/FLUJO-TRABAJO.md` y `CONTRIBUTING.md`).

Conteos verificados contra `contracts/manifest.json`: 34 agentes por perfil (V1, V2, Claude, Codex, Antigravity); 107 skills base (+ 24 contrib); 6 comandos opencode por perfil, 4 en Claude; 6 reglas en `claude/rules/common`; 2 rules de Antigravity; 6 hooks; 11 plantillas. Los 6 hooks quedan cableados por el settings generado (`internal/assets/settings.template.json`), con degradación de los que necesitan Python si el intérprete no está. Agentes Codex/Antigravity se regeneran con `node internal/assets/codex/tools/gen-agents.mjs` tras editar un agente fuente (doctor valida formato TOML y frontmatter en CI).

## Seguridad

Este repositorio no contiene claves, tokens ni datos personales. Solo se publica `settings.template.json` con valores de ejemplo.

Medidas aplicadas:

- `settings.json`, `.env` y `secrets/` están en `.gitignore` y no se commitean.
- `settings.template.json` define permisos por defecto: niega lectura de `.env` y `secrets/`, y pide confirmación para `npm install` y `git push`.
- El hook `hooks/secret-detect.sh` detecta claves privadas y tokens antes de commitear.
- `npm install` y `npm i` requieren confirmación explícita. Se prefiere `npm ci`.
- Si encuentra un secreto por accidente, repórtelo para revocarlo y purgarlo del historial.

## FAQ

**1. ¿Pierdo mi configuración actual al instalar?**

No. Ambos instaladores respaldan cada carpeta existente como `.backup-<fecha>` y nunca sobrescriben su `settings.json`. Si es primera vez, se crea uno desde `settings.template.json` para que complete sus claves.

**2. ¿Funciona igual en opencode y en Claude Code?**

Sí, con la misma base. opencode y Claude Code comparten roster y formato: los mismos agentes (33 especialistas + primario: `tonto jil` en V1 y `perfeck` en V2, ambos agente primario con acceso total a herramientas y tono en español neutro) y comandos por perfil (conteos en `contracts/manifest.json`), con el output-style `tonto-jil` que ajusta solo el tono (español neutro), no el comportamiento. Las skills base y las reglas son compartidas.

**3. ¿Por qué `@depurador` no responde después de instalar?**

En la mayoría de los casos falta reiniciar la aplicación. Cierre opencode o Claude Code por completo, ábralo de nuevo y pruebe `@depurador hola`. En opencode, use Tab para cambiar al primario `tonto jil` si desea el trato general.

**4. ¿Cómo actualizo o revierto?**

Para actualizar, repita el `git clone` o `git pull` y ejecute el instalador de su sistema; lo anterior queda respaldado. Para revertir, elimine las carpetas instaladas y renombre los respaldos `.backup-<fecha>` quitándoles el sufijo.

**5. ¿Por qué `playwright`, `fetch` o `go-docs` no aparecen, y cómo los activo?**

Están apagados por diseño: opencode no conecta MCPs bajo demanda dentro de una sesión, así que mantenerlos encendidos gasta proceso y contexto sin necesidad. Para usar uno, cambie `"enabled"` a `true` en `~/.config/opencode/opencode.jsonc` y reinicie opencode. `packet-tracer` sí está encendido, pero el agente primario no carga sus herramientas; delegue el trabajo de redes a un agente de infraestructura. Ver [Servidores MCP](#servidores-mcp-encendido-bajo-demanda).

## Contribuir

Si quiere aportar código o documentación, lea primero:

- [CONTRIBUTING.md](CONTRIBUTING.md): cómo trabajar en este repositorio, el modelo de ramas (`main` producción, `develop` desarrollo) y qué verifica CI.
- [AI_POLICY.md](AI_POLICY.md): política de contribuciones asistidas por IA.
- [SECURITY.md](SECURITY.md): la superficie real del proyecto y el canal para reportar vulnerabilidades.
- [docs/architecture.md](docs/architecture.md): la arquitectura del binario y de los assets embebidos, el mapa sobre el que todo cambio se apoya.

## Licencia

MIT. Ver `LICENSE`.

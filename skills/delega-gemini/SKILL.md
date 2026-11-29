---
name: delega-gemini
description: "Para delegar trabajo a Gemini vía Antigravity CLI (agy -p), con selección de modelo Carbon/Argon/Hydrogen y verificación. Úselo cuando diga dile a gemini, usa antigravity, usa carbon/argon. (antigravity, agy, gemini, delegar, headless)"
---

# Delega Gemini vía Antigravity CLI

## Para quien revisa este archivo

Esta skill existe para que el asistente principal pueda hablar con las IAs de Antigravity de Google usando la cuenta Gemini Pro o Ultra del usuario, sin que el usuario escriba comandos. El usuario habla en lenguaje normal, por ejemplo `dile al carbon que revise este archivo`, y el asistente traduce eso a `agy -p` en modo headless, verifica la respuesta y entrega evidencia. Sirve para aislar trabajo en un worker con contexto limpio, elegir modelo según complejidad y no mezclar credenciales entre personas.

## Instalación para el equipo

Cada integrante instala por su cuenta, con su propia cuenta Google. Nunca se comparten tokens ni sesiones.

1. Instale PerfeckCode desde el repositorio. En el PC del autor con Version V1, para otras personas con Version V2:

```powershell
git clone https://github.com/tontojil/PerfeckCode.git
cd PerfeckCode
powershell -ExecutionPolicy Bypass -File .\install.ps1 -Version V2
```

En macOS o Linux use `./install.sh`. El instalador respalda lo existente como `.backup-<fecha>` y nunca sobrescribe `settings.json`.

2. Instale Antigravity CLI si no existe y autentique una vez por persona:

```powershell
irm https://antigravity.google/cli/install.ps1 | iex
agy --version
agy
agy models
agy agents
```

El comando `agy` abre el navegador para login. Luego `agy models` debe listar `gemini-4-*` y `agy agents` debe listar `revisor` e `implementador` si se crearon en `~/.gemini/config/agents/`.

3. Reinicie opencode o Claude Code y pruebe con `@orquestador-gemini hola`.

## Uso hablando normal

El usuario no escribe `agy`. Escribe frases como estas y el agente `@orquestador-gemini` se encarga del comando, la verificación y los reintentos:

- `@orquestador-gemini dile al carbon high que revise C:/Proyecto/api/login.ts`
- `@orquestador-gemini usa argon para implementar lo del plan`
- `@orquestador-gemini dile al revisor que busque edge cases en este diff`

## Core Rule

**Usted nunca habla directo con Gemini. Usted delega con `agy -p` en modo headless, separa `stdout` de `stderr`, y verifica con evidencia fresca antes de declarar listo.**

Binario: `agy` en el PATH tras instalar. En Windows la ruta por defecto es `%LOCALAPPDATA%\agy\bin\agy.exe`. Si `agy` no está en el PATH, en PowerShell use `& "$env:LOCALAPPDATA\agy\bin\agy.exe"`. Autenticación previa con `agy` interactivo en navegador, una vez por persona. Cada integrante usa su propia cuenta Google, nunca se comparten credenciales. Sin sesión válida, headless falla con `authentication required`.

## When to Use

- El usuario dice `dile a gemini`, `dile al carbon`, `usa antigravity`, `usa el argon`.
- Tarea que conviene aislar en worker con contexto limpio: revisión, plan, implementación acotada, investigación de código.
- Pipeline o script que necesita respuesta de modelo sin abrir TUI.
- No usar cuando la tarea requiere diálogo interactivo, edición iterativa fina en el mismo contexto, o acceso a browser. En ese caso use sesión `agy` interactiva o `/swarm`.

## Modelos verificados el 2026-11-28

Lista verificada el 2026-11-28 con `agy models`. Cada cuenta puede ver slugs distintos según plan Pro o Ultra. Verifique siempre con `agy models` en su equipo.

- Arquitectura y verificación dura: `gemini-4-carbon-high`, `gemini-4-carbon-medium`, `gemini-4-carbon-low`.
- Código general y equilibrio: `gemini-4-argon-high`, `gemini-4-argon-medium`, `gemini-4-argon-low`.
- Rápido y barato: `gemini-4-hydrogen-high`, `gemini-4-hydrogen-medium`, `gemini-4-hydrogen-low`, `gemini-3.8-flash-low`.
- Orquestador con planner más ejecutor: `gemini-pro-orchestrator`, `gemini-pro-orchestrator-argon`, `gemini-pro-orchestrator-neon`.
- Otros disponibles: `gemini-4-neon-*`, `claude-opus-5-5-*`, `claude-sonnet-5-5-*`, `gpt-oss-120b-medium`.

Regla de selección:

1. Cambio que toca muchos archivos o decisión arquitectónica -> Carbon high.
2. Feature o bug acotado -> Argon high o medium.
3. Pregunta puntual, resumen, renombre -> Hydrogen low o Flash low.
4. Plan grande con ejecución -> Orchestrator.

Si el usuario nombra un modelo explícito, respételo. Si `--model` no existe, headless falla con exit distinto de cero y mensaje `ERROR`. No hay fallback silencioso. Eso es garantía, no error.

## Process

### 1. Verifique sesión y binario

```powershell
Test-Path -LiteralPath "$env:USERPROFILE\.gemini"
agy --version
agy models
```

Éxito: versión responde, por ejemplo `1.5.17`, y la lista incluye el modelo pedido.

### 2. Construya el prompt delegado

- Una sola instrucción autocontenida. Incluya ruta absoluta con `C:/`, lenguaje, criterio de aceptación y formato de salida esperado.
- Ejemplo débil: `revisa esto`.
- Ejemplo correcto: `En C:/Proyecto/api/login.ts revisa el manejo de user.email nulo tras la migración. Entrega causa, archivo:linea, fix mínimo y test de regresión. Responde en español neutro.`

### 3. Ejecute en headless

Básico:

```powershell
agy -p "En una frase: que es un rebase de git?" --model gemini-3.8-flash-low --output-format text
```

Con agente custom de Antigravity:

```powershell
agy -p "Revisa este diff por edge cases." --agent revisor --model gemini-4-carbon-high
```

Con esfuerzo explícito:

```powershell
agy -p "Diseña plan de caché para este servicio." --model gemini-4-argon-high --effort high
```

Salida estructurada para pipeline:

```powershell
agy -p "Lista 3 riesgos del cambio." --model gemini-4-argon-low --output-format json
```

Continuar conversación:

```powershell
agy -p "Ahora aplica el punto 2 del plan." --continue --model gemini-4-argon-high
```

Flags clave:

| Flag | Efecto |
|---|---|
| `-p`, `--print`, `--prompt` | Una sola prompt, imprime y sale. Es el modo que usted usa siempre para delegar. |
| `--model` | Fija slug. Si no existe, falla fuerte. |
| `--effort low/medium/high/xhigh/max` | Nivel de razonamiento según modelo. |
| `--agent` | Agente custom de `~/.gemini/config/agents/` o `.agents/agents/` del proyecto. Liste con `agy agents`. |
| `--output-format text/json/stream-json` | `text` para humano, `json` para metadatos, `stream-json` para progreso NDJSON. |
| `-c`, `--continue` | Continúa la conversación más reciente. |
| `--print-timeout 0s` | `0` espera sin límite. Fije valor solo en CI. |
| `--dangerously-skip-permissions` | Aprueba todo sin preguntar. Solo con autorización escrita. |

### 4. Maneje permisos sin TUI

En headless no hay prompt interactivo. Rige `agentMode` y `toolPermission`:

- `default`: ediciones con revisión y comandos sensibles piden aprobación. Sin quien apruebe, se deniega suave, exit 0, aviso en `stderr` con herramienta y regla para permitirla.
- `auto` desde `v1.5.7`: ediciones en workspace y comandos seguros o en sandbox corren solos. Riesgosos o irreversibles igual piden y se deniegan suave.
- Negar por adelantado en `~/.gemini/antigravity-cli/settings.json`:

```json
{
  "permissions": {
    "allow": [
      "command(git)",
      "command(regex:npm run (build|lint|test))",
      "write_file(src/)"
    ]
  }
}
```

Solo use `--dangerously-skip-permissions` si el usuario lo autoriza explícito y el workspace es desechable o versionado. Documente el riesgo en la respuesta.

### 4b. Cuota por hora, semana y mes para quien revisa

Antigravity no mide por hora exacta ni por mes calendario. Mide por grupo de modelos con dos ventanas: límite de 5 horas y límite semanal, más créditos AI para overage. El panel `/usage` muestra por grupo el porcentaje restante y la fecha de reseteo. El panel `/credits` muestra créditos restantes y link de upgrade.

En interactivo:

```text
/usage
/credits
```

En headless, que es lo que usted usa para verificar por el usuario:

```powershell
agy -p "/usage" --output-format text
agy -p "/credits" --output-format text
```

Salida real verificada el 2026-11-28 con exit 0:

```text
Gemini Models  Weekly Limit Remaining  100%  2026-12-05T05:21:38Z
Gemini Models  Five Hour Limit Remaining  100%  2026-11-28T10:21:38Z
Claude and GPT models  Weekly Limit Remaining  100%
Claude and GPT models  Five Hour Limit Remaining  100%
Remaining credits  0
Upgrade  https://antigravity.google/g1-upgrade
```

Reglas para informar:

1. Reporte siempre grupo, ventana, porcentaje y fecha de reseteo tal cual sale.
2. `/swarm`, Carbon high y Orchestrator consumen cuota mucho más rápido por ser multi-agente.
3. Si queda en 0 por ciento, proponga esperar al reseteo, cambiar a modelo de otro grupo con cuota o comprar créditos, nunca insista con reintentos.
4. Agregue este chequeo antes de un `/swarm` o de una delegación grande.

### 5. Itere máximo 3 veces

1. Si `stderr` avisa denegación suave, ajuste prompt para solo lectura o pida permiso para el comando exacto.
2. Si el modelo alucina rutas, reenvíe con `Test-Path` real y lista de archivos.
3. Si falla 2 veces igual, deténgase, guarde evidencia y pida decisión. No repita el mismo prompt.

### 6. Entregue con evidencia

Siempre incluya: comando exacto ejecutado, modelo y effort usados, salida recortada con lo útil, `stderr` relevante, exit code y qué falta por verificar.

## Subagentes y enjambre

- En TUI: `/agents` abre el panel para ver subagentes `running/done/error/killed`, entrar con Enter al detalle y aprobar con `Ctrl+K` o `A/D`. `Alt+J` salta al siguiente pendiente.
- Enjambre nativo: `/swarm` crea coordinador más workers en worktrees aislados con tablero compartido. Ideal para migración multi-paquete. Consume cuota mucho más rápido.
- Profundidad bajo demanda: `/boost`, `/goal`, `/plan`, `/run-workflow`.
- Delegación externa (comunidad): `spawn-agent` con Gemini CLI o Codex como workers, `antigravity-swarm` con `planner.py` y `orchestrator.py`. Úselos solo si el proyecto ya los tiene instalados.

## Output Contract

Entregue en este orden:

1. Comando `agy -p` exacto con modelo.
2. Respuesta útil del worker, sin relleno.
3. Evidencia: exit code, `stderr` si hubo, y verificación propia con comando fresco.
4. Siguiente paso o bloqueo explícito.

## Anexo - Referencias oficiales

Consulte antes de afirmar flags. No improvise sintaxis.

| Fuente | URL | Uso |
|---|---|---|
| Antigravity CLI headless | https://antigravity.google/docs/cli/headless | Sintaxis `-p`, formatos, permisos en headless |
| Antigravity CLI reference | https://antigravity.google/docs/cli/reference | Flags `--model`, `--effort`, `--agent`, `--mode` |
| Agents /agents | https://antigravity.google/docs/cli/commands/agents | Crear agentes en `config/agents/` y monitorear subagentes |
| Repo oficial CLI | https://github.com/google-antigravity/antigravity-cli | Instalación `agy`, requisitos, login |
| Subagents | https://antigravity.google/docs/subagents | Ciclo de vida y comunicación entre agentes |
| Permisos y sandbox | https://antigravity.google/docs/permissions | Reglas `allow/ask/deny`, modos `auto/default` |

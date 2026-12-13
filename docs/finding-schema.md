# Contrato único de hallazgo (`schemas/finding.schema.json`)

PerfeckCode tiene cuatro agentes revisores y la skill `revision-codigo`, pero hasta ahora cada uno reportaba sus defectos con su propio formato: dos corridas sobre los mismos hallazgos podían rankearlos distinto y nada era consumible por CI. Este documento fija el contrato: un hallazgo, un esquema JSON, un paquete Go determinista (`internal/finding`) y reglas de scoring, deduplicación y votación verificables.

El diseño está adaptado de [`openai/codex-security`](https://github.com/openai/codex-security) (Apache-2.0): el catálogo de `codeEvidence` con roles, la causa raíz por referencias ordenadas, la rúbrica de severidad por conjunción y la votación entre N corridas. La forma del motor de scoring (pesos base, multiplicadores, umbrales por severidad, normalización de alias y deduplicación exacta) está inspirada en [`Agent-Field/pr-af`](https://github.com/Agent-Field/pr-af), que **no tiene LICENSE**: se tomó solo la idea de diseño, sin copiar texto ni código.

## El contrato de campos

Un hallazgo es un objeto JSON conforme a `schemas/finding.schema.json` (draft 2020-12, `additionalProperties: false`). Un ejemplo completo y validado vive en `schemas/finding.example.json`; el test `TestExampleValidatesAgainstSchema` verifica que el ejemplo sigue cumpliendo el esquema.

| Campo | Tipo | Req. | Contrato |
|---|---|---|---|
| `id` | string | sí | Identificador estable del hallazgo (`F-001`). No cambia entre corridas. |
| `ruleId` | string | sí | Regla o dimensión que lo produjo (`sql-injection`, `auth-missing`). |
| `severity` | enum | sí | `critical`, `high`, `medium`, `low`, `informational`. |
| `confidence` | number | sí | Confianza del revisor en 0..1, separada de la severidad. |
| `path` | string | sí | Ruta relativa a la raíz del repo, separador POSIX `/`, sin barra inicial ni backslash. |
| `lineStart` / `lineEnd` | integer | sí | Rango de líneas afectado (base 1; `0` = sin línea). `lineEnd >= lineStart`. |
| `title` | string | sí | Abre con la acción del usuario y el impacto en el producto. |
| `body` | string | sí | Descripción completa para el revisor humano. |
| `codeEvidence` | array | sí | Fragmentos exactos de código con rol tipado. Ver abajo. |
| `rootCause` | object | sí | `summary` (el invariante violado en lenguaje llano) + `evidenceRefs`. |
| `remediationTests` | array string | no | Un test de regresión corto y verificable por entrada. |
| `preventiveControls` | array string | no | Un control preventivo por entrada. |
| `status` | enum | sí | `open`, `confirmed`, `resolved`, `false_positive`, `excluded`. |

La regla de estilo que viene con el contrato: el código va en `codeEvidence[].code`, nunca en la prosa, y cada fragmento es el más pequeño que prueba su paso.

## El enum de roles de `codeEvidence[]`

Cada fragmento declara un `id` estable (`^[A-Za-z][A-Za-z0-9-]*$`) y un `role` de este conjunto cerrado:

| Rol | Qué prueba |
|---|---|
| `user_input` | El dato controlado por el atacante se declara, decodifica o lee aquí. |
| `entrypoint` | La ruta o función expuesta por donde entra la petición. |
| `propagation` | Un paso intermedio que transforma o reenvía el valor controlado. |
| `root_control` | La operación donde falta o se burla el control (el corazón del defecto). |
| `sink` | La operación peligrosa que consume el valor (ejecución, escritura, consulta). |
| `outcome` | El estado posterior que un observador legítimo nota como daño. |
| `expected_control` | La comparación: el mismo control bien hecho en otro lugar del código. |

`rootCause.evidenceRefs` cita esos ids en orden desde la entrada del usuario hasta el resultado; la referencia `expected_control` va **después** del stack vulnerable, como contexto, no como paso del ataque.

## Por qué la severidad es una conjunción

La rúbrica (adaptada de `codex-security`) no califica "qué tan mal suena": la severidad es la **conjunción** de tres condiciones, y las tres deben estar establecidas.

- **critical**: Acceso (un atacante externo no autenticado puede explotar sin relaciones de confianza) **y** Impacto (cruza un límite de seguridad importante hacia datos protegidos, acciones privilegiadas o ejecución de código) **y** Evidencia (explotación demostrada o validación de código que prueba el camino completo).
- **high**: las tres condiciones establecidas con un actor de menor confianza (usuario interno, socio, colaborador invitado) y una capacidad nueva sustancial.
- **medium**: vulnerabilidad creíble con impacto concretamente acotado.
- **low**: debilidad soportada con daño menor y límites verificados de alcance.
- **informational**: oportunidad de endurecimiento sin capacidad no autorizada adicional demostrada.

La regla que gobierna todo: **la prueba faltante no es seguridad**. No se inventa camino de ataque y no se degrada solo porque la explotación no se demostró; la degradación se basa en restricciones verificadas, y lo que falta se declara en el `body`. La confianza (`confidence`) viaja separada de la severidad y nunca la sustituye.

## Cómo emitir un hallazgo desde cualquiera de los cuatro CLI

El contrato es el mismo para Claude Code, Codex CLI, OpenCode v1/v2 y Antigravity; lo único que cambia es dónde vive el agente que lo emite (`claude/agents`, `codex/agents`, `opencode/*/agents`, `antigravity/agents`). El procedimiento para un agente revisor es:

1. Ejecuta la pasada de revisión y decide severidad con la rúbrica de la conjunción, reportando la confianza aparte.
2. Escribe cada hallazgo como objeto JSON conforme a `schemas/finding.schema.json`: localiza los fragmentos exactos, asígnale un rol y un `id` estable a cada uno, ordena `evidenceRefs` de entrada a resultado y llena `remediationTests` y `preventiveControls` cuando aplique. Un archivo `findings.json` con un objeto por hallazgo es la unidad de intercambio entre agentes y entre corridas.
3. La herramienta consumidora (CI, merge-gate, reporte final) decodifica con `internal/finding.Finding` y aplica el pipeline determinista: `DeduplicateExact` → `ScoreFindings` → `Vote` cuando hay N corridas.

Ningún CLI necesita interpretar el paquete Go: basta con emitir JSON conforme. El paquete es la contraparte tipada para las herramientas que sí corren Go.

## Lógica determinista (`internal/finding`)

### Normalización de alias

Los revisores LLM emiten mayúsculas, vocabulario de PR-review y etiquetas triviales. `NormalizeSeverity` los mapea a la etiqueta canónica comparando en minúsculas y sin espacios de borde:

| Etiqueta emitida | Canónica |
|---|---|
| `critical`, `blocker` | `critical` |
| `high`, `important`, `major` | `high` |
| `medium`, `suggestion` | `medium` |
| `low`, `minor` | `low` |
| `informational`, `info`, `nitpick`, `trivia`, `trivial` | `informational` |

Un alias desconocido o una cadena vacía cae en el valor por defecto documentado, `informational`: una etiqueta que no se puede mapear es una etiqueta sin prueba, y la prueba faltante no es seguridad — el fallback nunca infla la prioridad.

### Scoring determinista

El puntaje es **peso base × confianza**, redondeado a 3 decimales con empates a par (`Round3`, semántica de `round(x, 3)` de Python):

| Severidad | Peso base | Umbral de confianza |
|---|---|---|
| `critical` | 1.0 | 0.2 |
| `high` | 0.7 | 0.3 |
| `medium` | 0.4 | 0.4 |
| `low` | 0.2 | 0.4 |
| `informational` | 0.1 | 0.5 |

Un hallazgo con confianza estrictamente menor que el umbral de su severidad se descarta antes de rankear. Las severidades graves aceptan confianza baja para no colarse los importantes por falta de prueba; las triviales exigen más respaldo.

Multiplicadores con nombre (`ApplyMultipliers`), para cuando el pipeline prueba la condición: `confirmed_evidence` ×1.3 (una corrida independiente confirmó la explotación), `challenged_evidence` ×0.5 (una corrida la refutó). Un nombre desconocido se ignora y el puntaje no cambia.

`ScoreFindings` filtra por umbral y ordena por puntaje descendente con orden estable: los empates conservan el orden de entrada, siempre.

### Deduplicación exacta

`DeduplicationKey` = ruta + rango de líneas + severidad **normalizada** (con separador `\x00`). `DeduplicateExact` conserva la primera aparición y el orden: dos CLI que reportan el mismo rango con `HIGH` y `high` colapsan en uno. Cambiar cualquier otra cosa — `lineEnd`, severidad, ruta — no colapsa: los casi-duplicados sobreviven porque pueden ser defectos distintos. Para casi-duplicados semánticos hay que usar revisión, no código.

### Votación entre N corridas

`Vote` recibe un veredicto por corrida (severidad canónica o alias, o la etiqueta `excluded`) y devuelve una severidad:

1. Gana la severidad **más común**.
2. En empate gana la **más grave** (`critical` > `high` > `medium` > `low` > `informational`).
3. La exclusión es un voto aparte: puede ganar **por conteo**, pero **pierde los empates** contra cualquier severidad evaluada.
4. Si gana la exclusión (conteo estrictamente mayor, o todas excluidas), el hallazgo sale con `keep=false`.

Una etiqueta no reconocida aborta con `ErrInvalidVote` en vez de doblar el voto hacia el valor por defecto; un veredicto que no se entiende es un fallo visible, no un voto fantasma.

## Atribución

- **`openai/codex-security`** (Apache-2.0): el contrato de `codeEvidence` con roles y `rootCause.evidenceRefs` ordenados, `remediationTests`, `preventiveControls`, la rúbrica de severidad por conjunción y las reglas de votación. Adaptado, no copiado tal cual; el origen y la licencia quedan citados en el propio esquema (`description` del `$id`) y en este documento.
- **`Agent-Field/pr-af`** (sin LICENSE): inspiración de diseño para el motor de scoring (pesos base por severidad, multiplicadores, umbrales por confianza, normalización de alias, deduplicación exacta y decisión de review-event). Sin copia de texto ni de código; los números concretos de este documento son de PerfeckCode.

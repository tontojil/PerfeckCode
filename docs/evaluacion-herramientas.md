# Evaluación de herramientas de terceros

Referencia sobre los tres proyectos de terceros evaluados en la feature
`estandarizacion-refs`, escrita para un lector escéptico.

Reglas del documento:

- Toda cifra cita su fuente: archivo, tamaño del benchmark o "su documentación".
- Ninguna cifra publicada por estos proyectos fue reproducida aquí: están
  marcadas "no verificado en este repositorio" y describen lo que sus autores
  afirman, no lo que este repositorio mide.
- Los enlaces internos apuntan solo a archivos que existen en el árbol
  embebido; un enlace interno que no se envía es un defecto (S6 del ODD).

## 1. Ponytail

| Atributo | Dato | Fuente |
|---|---|---|
| Repositorio | `github.com/DietrichGebert/ponytail` | El proyecto |
| Licencia | MIT | El proyecto |
| Sitio | ponytail.dev | El proyecto |
| Forma | Un único prompt/ruleset; no requiere plugin ni runtime | Su documentación |

**Qué es.** Un ruleset que obliga al agente a recorrer una escalera de solución
mínima antes de escribir código (su documentación).

**Cifras publicadas** — su benchmark: 39 tareas, 5 corridas por tarea;
no verificado en este repositorio.

| Métrica | Cambio reportado |
|---|---|
| Líneas producidas | −53 % |
| Tiempo | −41 % |
| Costo | −26 % |
| Tokens | −45 % |

**Salvaguardas declaradas por el propio proyecto** (su documentación):
perezoso sobre la solución, nunca sobre la lectura; la validación en fronteras
de confianza, el manejo de pérdida de datos, la seguridad y la accesibilidad
nunca se recortan.

**Qué tomó PerfeckCode.** La escalera y la lista de preservación están
materializadas en `internal/assets/skills/simplify-codebase/SKILL.md`
(modo Survey antes que Change; preservación explícita de la validación en
fronteras de confianza, la prevención de pérdida de datos, la seguridad y la
accesibilidad). Todos los requisitos de verificación existentes se mantienen:
la skill exige trazado de contratos y verificación antes de cualquier corte.
Además, la escalera vive en este árbol como contenido propio:
`internal/assets/skills/minimalismo/` y
`internal/assets/claude/rules/common/minimalismo.md`, más las secciones
"Minimalismo: la escalera antes de escribir" añadidas al final de
`internal/assets/codex/AGENTS.md`, `internal/assets/opencode/v1/AGENTS.md`,
`internal/assets/opencode/v2/AGENTS.md` y
`internal/assets/antigravity/rules/perfeckcode-core.md`.
Nota de atribución: el `NOTICE.md` de `simplify-codebase` registra como origen
`tt-a1i/archify` (MIT), y el `NOTICE.md` de `minimalismo` registra
`DietrichGebert/ponytail` (MIT) como origen de la escalera. No se copió literal
el prompt original y se adaptó la escalera, no su plugin ni su runtime.

**Qué no se hizo.** No se instaló su plugin; nada de su runtime está en la
máquina del usuario. Las cifras de su benchmark no se replicaron aquí.

## 2. Elephant-Goldfish Model

| Atributo | Dato | Fuente |
|---|---|---|
| Repositorio | `github.com/google/elephant-goldfish-model` | El proyecto |
| Licencia | Apache-2.0 | El proyecto |
| Sitio | egm.dev | El proyecto |
| Forma | Plugin por marketplace de cada CLI (Claude Code, Codex, Antigravity) | Su documentación |

**Qué es.** Una sesión "Elephant" redacta un plan con el contexto completo del
proyecto; revisores "Goldfish" recién creados leen solo el plan escrito, sin la
conversación que lo produjo (su documentación).

**Por qué importa.** Es el mecanismo más barato conocido para detectar un plan
que solo tiene sentido para el agente que lo escribió: el revisor que no vio la
conversación no puede heredar sus presupuestos implícitos (razonamiento de
diseño del proyecto; no verificado en este repositorio).

**Qué tomó PerfeckCode.** El paso de revisión con ojos frescos está
materializado en `internal/assets/skills/desarrollo-con-subagentes/`: el
`SKILL.md` exige que el revisor vea solo lo escrito — nunca la conversación
que produjo el plan — con su límite declarado (una revisión es
retroalimentación, no prueba), y el método está desarrollado en
`references/revision-a-ojos-frescos.md`. Además, el revisor de tarea recibe
solo el diff escrito en un archivo y nunca el historial de la sesión que lo
produjo (ciclo por tarea, pasos 2 y 4).
Nota de atribución: el `NOTICE.md` de esa skill registra `obra/superpowers`
(MIT) como origen del ciclo y `google/elephant-goldfish-model` (Apache-2.0)
como origen del método de ojos frescos; no se copió texto de
elephant-goldfish, se adaptó el método.

**Qué no se hizo.** No se vendió en este repositorio. Cada CLI lo instala desde
su propio marketplace de plugins, fuera del alcance de este instalador.

Comandos de instalación, tal como los publica el proyecto (su documentación):

```text
# Claude Code
claude plugin marketplace add google/elephant-goldfish-model
claude plugin install egm@egm

# Codex
codex plugin marketplace add google/elephant-goldfish-model
codex plugin add egm@egm

# Antigravity
agy plugin install https://github.com/google/elephant-goldfish-model
```

## 3. Caveman

Los dos componentes tienen perfiles de riesgo opuestos y se evalúan por
separado. Repositorio `github.com/JuliusBrussee/caveman`, Apache-2.0,
docs.caveman.so (el proyecto).

### 3.1 La skill: respuestas más cortas

| Atributo | Dato | Fuente |
|---|---|---|
| Medición honesta del proyecto | 3 % más corto que un "Answer concisely" simple | Su documentación |
| En su nivel más fuerte | 35 % más corto | Su documentación |
| Costo fijo de las reglas | ≈ 1 160 tokens de entrada | Su documentación |
| Consecuencia | En tareas cortas el costo total puede SUBIR; su documentación lo dice explícitamente | Su documentación |
| Preservación | Código y errores exactos se conservan | Su documentación |

Veredicto: bajo valor para este repositorio. Su función se solapa con
`internal/assets/skills/humanizer/SKILL.md` y
`internal/assets/skills/avoid-ai-writing/SKILL.md`, ya presentes en el catálogo.

### 3.2 El proxy: "leer menos"

| Atributo | Dato | Fuente |
|---|---|---|
| Origen de la cifra 42,9 % de sesión más barata | Su benchmark: 32 tareas, Sonnet 5.5, sin roturas de caché; no es facturación de producción y no está verificado en este repositorio | Su documentación |
| Mecanismo | Proceso local que intercepta el tráfico del agente y recorta la salida de herramientas, guardando cada original en disco para que el agente lo recupere | Su documentación |
| Requisito | Node 22.13+ | Su documentación |
| Telemetría por defecto | Sí: comandos ejecutados, conteo de tokens, un ID de instalación aleatorio, sistema operativo e IP; nunca prompts, código ni rutas de archivos | Su documentación |
| Cómo apagarla | `caveman telemetry off` o `DO_NOT_TRACK=1` | Su documentación |
| Modelo "Auto" | Envía la consulta, con todo lo que el agente adjuntó, a Caveman Cloud, solo tras iniciar sesión | Su documentación |

Veredicto: la skill es opcional y barata de ignorar; el proxy es un runtime que
ve sus claves y sus prompts. Por eso es opt-in: nunca se instala
automáticamente y ningún instalador de este repositorio lo habilita.

## 4. Política de integración de PerfeckCode

Esta política es decisión propia de este repositorio y no deriva de los
proyectos evaluados:

1. **Se integra** contenido estático y auditable: prompts, reglas, skills y
   plantillas que viajan en el árbol embebido, con `NOTICE.md`, licencia y
   origen declarado, y verificables en CI.
2. **Se documenta pero no se instala** ningún plugin de marketplace: su código
   y sus actualizaciones quedan fuera de la auditoría de este instalador, así
   que solo se registran los comandos oficiales para quien decida instalarlos
   por su cuenta.
3. **No se habilita por defecto** nada que interpole el tráfico del agente o
   envíe telemetría: un runtime que ve claves y prompts es una decisión
   humana explícita, nunca un efecto lateral de `install`.

### Resumen en una pantalla

| Proyecto | Licencia | Qué tomamos | Qué no tomamos | Riesgo que rechazamos |
|---|---|---|---|---|
| Ponytail | MIT | La escalera de solución mínima y su lista de preservación, como contenido propio en `simplify-codebase` | Su plugin y su runtime | Adoptar sus cifras (−53 %, −41 %, −26 %, −45 %) como si estuvieran verificadas aquí |
| Elephant-Goldfish | Apache-2.0 | El método de revisión con ojos frescos, materializado en `desarrollo-con-subagentes` | Vendió e instalación automática del plugin | Código de marketplace que este instalador no audita |
| Caveman (skill) | Apache-2.0 | Nada: solapa `humanizer` y `avoid-ai-writing` | La skill como instrucción por defecto | Subir el costo total en tareas cortas (≈ 1 160 tokens fijos, su documentación) |
| Caveman (proxy) | Apache-2.0 | Nada | Toda su ejecución local | Runtime que intercepta tráfico, ve claves y prompts, y envía telemetría por defecto |

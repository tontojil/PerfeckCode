<!-- Formato originado en open-gsd/gsd-core (MIT) — templates/VALIDATION.md: Per-Task Verification Map y Sampling Rate; templates/phase-prompt.md: bloque must_haves goal-backward. -->
# Mapa de verificación — {{FEATURE_NAME}}

## Meta

- **Feature:** {{FEATURE_NAME}}
- **Linked tasks:** `specs/{{FEATURE_NAME}}/tasks.md`
- **Sampling rate:** {{100% | cada N tareas}} — <!-- 100% cuando hay amenazas a datos, dinero o seguridad; muestreo solo en refactors de bajo riesgo -->

## Mapa por tarea

<!--
  Cada tarea de tasks.md lleva UNA fila. Sin comando automatizado que la
  verifique, la fila no cierra y la tarea no cuenta como completa.
  Amenaza = qué se rompe y quién lo sufre si este requisito miente.
-->

| ID | Ola | Requisito | Amenaza | Tipo de prueba | Comando automatizado | Estado |
|---|---|---|---|---|---|---|
| T001 | 1 | FR-001 | {{QUE_SE_ROMPE_SI_MIENTE}} | unit | `{{COMANDO_TEST}}` | ⏳ |
| T002 | 1 | FR-002 | {{QUE_SE_ROMPE_SI_MIENTE}} | integración | `{{COMANDO_TEST}}` | ⏳ |
| T003 | 2 | FR-003 | {{QUE_SE_ROMPE_SI_MIENTE}} | contract | `{{COMANDO_TEST}}` | ⏳ |

<!-- Estado: ⏳ pendiente · ✅ verificada · ❌ falla. Ola = wave de ejecución (las tareas con la misma ola pueden correr en paralelo). -->

## must_haves (goal-backward)

<!--
  Se define ANTES de ejecutar la fase: qué debe ser VERDAD al terminar,
  no qué pasos se van a dar. Goal-backward: se parte del estado final
  deseado y se retrocede hasta evidencia verificable por comando.
-->

### verdades

<!-- Enunciados medibles. Si no se puede verificar con un comando, no es una verdad. -->

- {{VERDAD_MEDIBLE_1}}
- {{VERDAD_MEDIBLE_2}}

### artefactos

<!-- Mínimo de líneas excluye en blanco; contains acepta varias cadenas separadas por `;`. -->

| Artefacto | Mínimo de líneas | Exports / símbolos | Debe contener |
|---|---|---|---|
| `{{PATH}}` | ≥ {{N}} | {{EXPORTS}} | {{CADENA_1}}; {{CADENA_2}} |
| `{{PATH}}` | ≥ {{N}} | {{EXPORTS}} | {{CADENA_1}}; {{CADENA_2}} |

### enlaces_clave

<!-- Cada enlace entre piezas debe poder verificarse con un patrón concreto. -->

| Enlace | Patrón verificable |
|---|---|
| `{{ARCHIVO_A}}` → `{{ARCHIVO_B}}` | `grep -c '{{PATRON}}' {{ARCHIVO_A}}` |
| `{{ARCHIVO_A}}` → `{{ARCHIVO_B}}` | `grep -c '{{PATRON}}' {{ARCHIVO_A}}` |

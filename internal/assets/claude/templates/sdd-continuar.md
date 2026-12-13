---
fase: {{explore | spec | design | tasks | apply | verify}}
tarea: T{{N}}
total_tareas: {{TOTAL}}
estado: {{en_curso | bloqueada | completada}}
---
<!-- Formato originado en open-gsd/gsd-core (MIT) — templates/continue-here.md. -->

# Continuar aquí — {{FEATURE_NAME}}

> **Propósito:** handoff de sesión en `.planning/CONTINUAR.md`. Al REANUDAR se BORRA este archivo y se actualiza `.planning/ESTADO.md` con lo que siga vigente — nunca viven duplicados.

## estado_actual

<!-- Una frase: qué se está haciendo y en qué punto exacto quedó. -->

{{QUE_SE_ESTA_HACIENDO_Y_DONDE_QUEDO}}

## trabajo_completado

<!-- Solo trabajo VERIFICADO. Marcar sin verificación es mentirle a la próxima sesión. -->

- [x] {{TAREA_O_PASO}} — {{COMO_SE_VERIFICO}}
- [x] {{TAREA_O_PASO}} — {{COMO_SE_VERIFICO}}

## trabajo_pendiente

- [ ] {{TAREA_O_PASO}} — {{QUE_REQUIERE}}
- [ ] {{TAREA_O_PASO}} — {{QUE_REQUIERE}}

## decisiones_tomadas

| Decisión | Razón |
|---|---|
| {{DECISION}} | {{POR_QUE}} |

## bloqueos

<!-- Sin bloqueos, dejar la fila de ejemplo fuera y escribir "Ninguno". -->

| Bloqueo | Qué lo destraba |
|---|---|
| {{BLOQUEO}} | {{COMO_SE_DESBLOQUEA}} |

## siguiente_accion

<!-- LA primera acción concreta de la próxima sesión: comando o path exacto, no una intención. -->

`{{PRIMER_COMANDO_O_ARCHIVO_A_ABRIR}}`

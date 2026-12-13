<!-- Formato originado en open-gsd/gsd-core (MIT) — templates/state.md: Accumulated Context, Session Continuity y límite duro de 100 líneas. -->
# Estado — {{FEATURE_NAME}}

> **Propósito:** digest vivo del feature en `.planning/ESTADO.md`. Lo reescribe el agente al final de cada sesión de trabajo.
>
> **Regla dura:** menos de 100 líneas, siempre. Se REESCRIBE, nunca se anexa. Si al reescribir supera el límite, se condensa o elimina lo más viejo primero — el contexto viejo vive en los commits y en `specs/`, no aquí.

## Meta

- **Feature:** {{FEATURE_NAME}}
- **Fase actual:** {{explore | spec | design | tasks | apply | verify}}
- **Actualizado:** {{DATE}} por {{AUTHOR}}

## Posición actual

| Campo | Valor |
|---|---|
| Tarea en curso | T{{N}} — {{TITLE}} |
| Último checkpoint validado | {{QUE_SE_VALIDO_Y_COMO}} |
| Próximo checkpoint | {{QUE_FALTA_PARA_CERRAR_LA_FASE}} |

## Métricas de avance

| Métrica | Valor |
|---|---|
| Tareas completadas | {{X}} / {{TOTAL}} |
| Batch de apply actual | {{N}} |
| Compuerta de ambigüedad | ✅ / ❌ (puntaje {{SCORE}}) |
| Tests | {{PASS}} pasando / {{FAIL}} fallando |

## Contexto acumulado

<!--
  Solo lo que un agente nuevo necesita y NO puede deducir del repo en
  minutos. Lo obsoleto se borra, no se marca: este archivo no es un log.
-->

| Tema | Contexto que sobrevive a la sesión |
|---|---|
| Decisiones | {{DECISION_Y_POR_QUE}} |
| Gotchas | {{RESTRICCION_NO_OBVIA_O_WORKAROUND}} |
| Estado del entorno | {{RAMA, MIGRACIONES, SERVICIOS, FLAGS}} |

## Continuidad de sesión

| Campo | Valor |
|---|---|
| Último comando corrido | `{{COMANDO}}` → {{RESULTADO}} |
| Siguiente comando | `{{COMANDO}}` |
| Bloqueos abiertos | {{NINGUNO_O_DESCRIPCION}} |

## Referencias

- `.planning/CONTINUAR.md` — handoff detallado si la sesión se corta a mitad de tarea
- `specs/{{FEATURE_NAME}}/tasks.md` — lista canónica de tareas

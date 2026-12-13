<!-- Formato originado en open-gsd/gsd-core (MIT) — templates/spec.md: Ambiguity Report e Interview Log. -->
# Ambigüedad — {{FEATURE_NAME}}

## Meta

- **Feature:** {{FEATURE_NAME}}
- **Author:** spec-author
- **Status:** bloqueado | aprobado
- **Date:** {{DATE}}
- **Compuerta:** total ≤ 3 y ninguna dimensión sobre su umbral

## Qué mide este informe

<!--
  Puntaje de ambigüedad por dimensión: 0 = definido y verificable,
  5 = indefinible hoy. Una pregunta abierta sin resolución suma al puntaje.
  MIENTRAS EL PUNTAJE EXCEDA LA COMPUERTA, NO SE INICIA EL PLANNING:
  primero se entrevista, después se planifica.
-->

| Dimensión | Qué cuenta como ambigüedad | Puntaje (0–5) | Umbral por dimensión | Estado |
|---|---|---|---|---|
| Alcance | Frontera In/Out sin acordar; features solapadas o indefinidas | {{0-5}} | ≤ 1 | ✅ / ❌ |
| Criterios de aceptación | Escenarios Given/When/Then ausentes o no medibles | {{0-5}} | ≤ 1 | ✅ / ❌ |
| Restricciones técnicas | Stack, performance, seguridad o constitución sin confirmar | {{0-5}} | ≤ 1 | ✅ / ❌ |
| Datos / entradas | Fuentes, formatos, volúmenes o contratos sin definir | {{0-5}} | ≤ 1 | ✅ / ❌ |
| **Total** | — | {{SUMA}} | **≤ 3** | ✅ / ❌ |

**Veredicto:** {{PROCEDER_A_PLANIFICAR | RE-ENTREVISTAR}} — <!-- motivación en una frase -->

## Preguntas abiertas

<!--
  Cada ambigüedad detectada vive aquí hasta resolverse. Si se adopta la
  propuesta por defecto sin decidir conscientemente, la fila NO cierra.
-->

| # | Dimensión | Pregunta | Propuesta por defecto | Resolución |
|---|---|---|---|---|
| A1 | {{DIMENSION}} | {{PREGUNTA}} | {{DEFAULT_SI_NO_RESPONDEN}} | {{QUIEN_Y_CUANDO_DECIDIO}} |
| A2 | {{DIMENSION}} | {{PREGUNTA}} | {{DEFAULT_SI_NO_RESPONDEN}} | {{QUIEN_Y_CUANDO_DECIDIO}} |

## Entrevista log

<!--
  Rondas sucesivas hasta cerrar la compuerta. Cada ronda ataca las
  dimensiones en rojo con una perspectiva distinta; repetir la misma
  perspectiva sin nueva información no cuenta como ronda.
-->

| Ronda | Perspectiva | Pregunta | Decisión |
|---|---|---|---|
| 1 | Usuario / product owner | {{PREGUNTA}} | {{DECISION}} |
| 1 | Técnica / arquitectura | {{PREGUNTA}} | {{DECISION}} |
| 2 | Datos / integraciones | {{PREGUNTA}} | {{DECISION}} |
| 2 | Operación / soporte | {{PREGUNTA}} | {{DECISION}} |

---

**Al aprobar:** marcar Status `aprobado` y recién entonces escribir `specs/{{FEATURE_NAME}}/requirements.md`. Si el puntaje vuelve a subir durante el design (aparece ambigüedad nueva), detener y reabrir este informe antes de seguir.

## Referencias

- `specs/{{FEATURE_NAME}}/proposal.md` — alcance declarado que se audita aquí
- `specs/{{FEATURE_NAME}}/requirements.md` — solo se escribe con la compuerta en verde

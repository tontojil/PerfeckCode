# Política de contribuciones asistidas por IA

PerfeckCode acepta contribuciones asistidas por IA, pero el humano que las envía es responsable de cada línea. Adaptado de la política de gentle-ai a este repo.

## Responsabilidad humana

- Quien abre la PR debe entender el cambio completo y poder explicarlo: qué hace, por qué, y qué riesgos tiene.
- Toda afirmación técnica en la PR ("los tests pasan", "está verificado") exige evidencia fresca: comando corrido y salida visible en esta sesión.

## Revelación

- Declare en la PR el uso material de IA (qué herramienta y en qué partes): código generado, revisión de diffs, ideas de diseño.
- No oculte asistencia detrás de texto que parezca autoría humana sin revisión.

## Revisión y atribución

- Nada de huella de IA en commits: sin `Co-Authored-By` ni variantes (el hook PreToolUse `validate-safe-ops` bloquea el comando `git commit` que la contenga; `--no-verify` está prohibido).
- La primera pasada es determinista y barata (`ci-verify.yml` + OCR sobre el diff); el juicio final es del revisor. "OCR sin hallazgos" nunca es aprobación de merge.

## Calidad de la entrega

- Sin duplicación de autoridad: si algo ya existe (catálogo, manifiesto, registro), se actualiza en el mismo cambio en vez de crear una segunda fuente.
- Sin secretos, sin rutas personales, sin archivos temporales en el diff.
- Base de toda PR de feature: `develop`. `main` es producción final y punto de restauración.

## Enforcement

- Una PR sin verificación ejecutable, fuera de alcance o con secretos se cierra sin merge.
- Reincidir en "listo" sin evidencia puede derivar en rechazo de futuras contribuciones asistidas.

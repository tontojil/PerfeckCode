# Meta (Facebook / Instagram) — conjunto de controles de auditoría

Adaptado en español de `meta-audit.md` de AgriciDaniel/claude-ads (MIT; ver `NOTICE.md`).

Regla de frescura: cualquier dato específico de la plataforma (precios, mínimos de presupuesto,
etiquetas de interfaz, versiones de API, reglas de categorías especiales) debe citar fuente y
fecha vigentes. Ver `references/frescura-de-fuentes.md`.

Estados por control: `pass`, `fail`, `unknown`, `not_applicable`. Sin evidencia no se califica.
Severidad al confirmar: critical 5, high 3, medium 1, informational 0.

## Controles

| # | Qué verificar | Falla común | Evidencia para llamarlo hallazgo | Severidad |
|---|---|---|---|---|
| 1 | Píxel instalado y disparando | No hay píxel o dispara en páginas que no son de conversión | Events Manager con eventos recibidos de la cuenta | critical |
| 2 | Píxel + Conversions API con deduplicación | La misma venta se cuenta dos veces (navegador y servidor) | `event_id`/`event_name` idénticos en ambos envíos; prueba de eventos en Events Manager | critical |
| 3 | Alineación objetivo / evento optimizado | Campaña de ventas optimizada a clics o a eventos sin valor | Configuración del conjunto + evento de optimización real | critical |
| 4 | Categoría especial de anuncios | Vivienda, empleo o servicios financieros sin restricciones requeridas | Declaración de categoría + políticas vigentes aplicadas | critical |
| 5 | Calidad de coincidencia de eventos (EMQ) | Eventos con baja calidad de coincidencia sin diagnóstico | Calificación por evento en Events Manager | high |
| 6 | Dominio verificado | Dominio publicitante sin verificar | Estado de verificación del dominio | high |
| 7 | Eventos estándar vs personalizados | Evento personalizado que pierde señal de optimización | Catálogo de eventos vs objetivos de las campañas | high |
| 8 | Fatiga creativa | Frecuencia creciente con CTR decreciente en el mismo público | Series por anuncio vs línea base comparable del propio periodo | high |
| 9 | Solapamiento de audiencias | Conjuntos compitiendo por las mismas personas en subasta | Herramienta de solapamiento + conjuntos activos simultáneos | high |
| 10 | UTM en todos los anuncios | Parámetros ausentes o inconsistentes | URL final del anuncio vs datos propios (ventas, sesiones) | high |
| 11 | Fase de aprendizaje y reinicios | Ediciones repetidas que reinician el aprendizaje | Historial de ediciones del conjunto | medium |
| 12 | Frecuencia prospecting / retargeting | Sobre-exposición en retargeting de audiencia pequeña | Frecuencia por ventana vs público y objetivo | medium |
| 13 | Audiencias de exclusión ausentes | Compradores recientes siguen siendo impactados con oferta general | Reglas de exclusión del conjunto | medium |
| 14 | Ventana y modelo de atribución | Ventana predeterminada usada sin decisión escrita | Ajuste de atribución + criterio del dueño | medium |

## Notas

- Cuenta sin historial (arranque o relanzamiento): los controles que dependen del pasado
  (fatiga, reinicios, comparabilidad histórica) se marcan `not_applicable` o `unknown` con la
  razón escrita; no se penaliza a una cuenta nueva por no tener métricas históricas.
- En arranque priorice integridad de señal (1-7), alineación de objetivo y cumplimiento de
  categoría especial antes de métricas de rendimiento.
- El aprendizaje, la fatiga y la comparabilidad histórica nunca se evalúan sin línea base
  comparable del propio período del anunciante.

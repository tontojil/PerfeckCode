# Microsoft Advertising (Bing) — conjunto de controles de auditoría

Adaptado en español de `microsoft-audit.md` de AgriciDaniel/claude-ads (MIT; ver `NOTICE.md`).

Regla de frescura: cualquier dato específico de la plataforma (precios, mínimos de presupuesto,
etiquetas de interfaz, versiones de API, plazos de deprecación) debe citar fuente y fecha
vigentes. Ver `references/frescura-de-fuentes.md`.

Estados por control: `pass`, `fail`, `unknown`, `not_applicable`. Sin evidencia no se califica.
Severidad al confirmar: critical 5, high 3, medium 1, informational 0.

## Controles

| # | Qué verificar | Falla común | Evidencia para llamarlo hallazgo | Severidad |
|---|---|---|---|---|
| 1 | Etiqueta UET instalada y única | Sin UET, o múltiples etiquetas duplicadas disparando | Estado del tag + eventos recibidos; duplicados contados | critical |
| 2 | Metas de conversión definidas y correctas | Todo cuenta como conversión (visitas, clics y ventas mezcladas) | Lista de metas + rol de conteo por meta | critical |
| 3 | Consentimiento mapeado evento por evento | Eventos sin señal de consentimiento (`adStorageConsent`) en tráfico regulado | Campo de consentimiento por evento + tráfico en la región afectada | critical |
| 4 | Importación desde Google Ads validada | Importar y nunca revisar: campañas, pujas o metas importadas con error | Historial de importación con avisos pendientes sin tratar | high |
| 5 | Importación programada con estado monitoreado | Import programado que falla en silencio y la cuenta queda desactualizada | Registro de última ejecución con resultado | high |
| 6 | Conversiones mejoradas | Sin señales mejoradas activas con decisión escrita | Configuración vigente de la cuenta | high |
| 7 | Estructura y presupuesto propios | Copia de Google sin presupuesto ni objetivos locales | Distribución de presupuesto + objetivos por campaña | medium |
| 8 | Anuncios responsivos con activos suficientes | Pocas variaciones de titulares y descripciones | Recuento de activos por anuncio | medium |
| 9 | Copia de anuncio adaptada, no calcada | Mismo texto que Google sin adaptación a la audiencia | Textos publicados en ambas plataformas | medium |
| 10 | Impression share y contexto de puja | Comparar CPC sin normalizar geografía, moneda y estación | Reporte con segmentos declarados en la comparación | medium |
| 11 | Red de audiencias decidida | Inventario de partner/red activo sin control ni revisión | Ajuste de red + rendimiento por red | medium |

## Notas

- Para anunciantes que también están en Google, la pregunta base es: ¿la importación
  representa una estrategia propia o una copia sin decision? Sin evidencia de revisión,
  el control de importación queda `unknown`, no `pass`.
- Comparaciones de costo entre Microsoft y Google se hacen solo sobre la cuenta propia con
  la misma definición de conversión y misma moneda.

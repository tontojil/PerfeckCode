# TikTok Ads — conjunto de controles de auditoría

Adaptado en español de `tiktok-audit.md` de AgriciDaniel/claude-ads (MIT; ver `NOTICE.md`).

Regla de frescura: cualquier dato específico de la plataforma (precios, mínimos de presupuesto,
etiquetas de interfaz, versiones de API, plazos de migración) debe citar fuente y fecha vigentes.
Ver `references/frescura-de-fuentes.md`.

Estados por control: `pass`, `fail`, `unknown`, `not_applicable`. Sin evidencia no se califica.
Severidad al confirmar: critical 5, high 3, medium 1, informational 0.

## Controles

| # | Qué verificar | Falla común | Evidencia para llamarlo hallazgo | Severidad |
|---|---|---|---|---|
| 1 | Píxel / Events API con deduplicación y `ttclid` | Compras sin atribución por eventos duplicados o sin `ttclid` | Eventos recibidos con claves idénticas por copia; prueba de eventos | critical |
| 2 | Video vertical nativo | Activo horizontal recortado o con letterbox | Activo publicado vs especificación de formato vigente citada con fecha | high |
| 3 | Gancho en los primeros segundos | El anuncio no retiene: la caída ocurre antes del mensaje | Retención de video (p. ej. 3-6 segundos) vs propios anuncios comparables | high |
| 4 | Fatiga creativa | Mismos conceptos en rotación larga con CTR decreciente | Series por anuncio vs línea base comparable propia | high |
| 5 | Presupuesto y licitación coherentes | Presupuesto repartido en demasiadas campañas sin volumen | Distribución de presupuesto + gasto y entrega por campaña | high |
| 6 | Música y audio con licencia comercial | Audio comercial no autorizado para uso de negocio | Fuente del audio (biblioteca comercial vs trendy personal) | high |
| 7 | Contenido con apariencia nativa | Anuncio con estética publicitaria clásica que la audiencia salta | Comparación del activo con el formato nativo de la plataforma | medium |
| 8 | Conceptos distintos, no variantes | Recortes de color vendidos como pruebas creativas | Recuento de conceptos materialmente distintos en rotación | medium |
| 9 | Spark Ads con autorización | Publicar contenido orgánico sin permiso del creador | Autorización vigente del video vinculado | medium |
| 10 | Estructura de campaña | Una campaña única para todo el negocio | Estructura vs objetivo por campaña | medium |
| 11 | CTA y zonas seguras | CTA ausente o texto tapado por la interfaz | Previsualización por ubicación + especificación vigente | medium |
| 12 | Catálogo / tienda sincronizada | Productos sin catálogo activo en campañas de tienda | Estado de integración de catálogo | medium |
| 13 | Ubicaciones y dayparting | Entrega sin control de ubicación ni horario | Configuración vigente + decisión escrita | medium |

## Notas

- La métrica `conversion` del reporte de la plataforma cuenta el evento de optimización
  seleccionado; no es intercambiable con otras definiciones de conversión. Nombre siempre
  qué evento se midió.
- Verifique datos migratorios o de API solo con fuente oficial con fecha; una regla de
  plataforma tomada de un aviso vencido no genera hallazgo.

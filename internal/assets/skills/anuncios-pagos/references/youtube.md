# YouTube Ads — conjunto de controles de auditoría

Adaptado en español de `youtube-audit.md` de AgriciDaniel/claude-ads (MIT; ver `NOTICE.md`).

Regla de frescura: cualquier dato específico de la plataforma (formatos, etiquetas de interfaz,
reglas de inventario, mínimos de presupuesto) debe citar fuente y fecha vigentes.
Ver `references/frescura-de-fuentes.md`.

Estados por control: `pass`, `fail`, `unknown`, `not_applicable`. Sin evidencia no se califica.
Severidad al confirmar: critical 5, high 3, medium 1, informational 0.

## Controles

| # | Qué verificar | Falla común | Evidencia para llamarlo hallazgo | Severidad |
|---|---|---|---|---|
| 1 | Meta de conversión o compromiso explícita y su rol de conteo | Métrica primaria sin definir: nadie sabe qué optimiza la campaña | Configuración de campaña + definición escrita de la meta | critical |
| 2 | Medición conciliada (clics, vistas, view-through, asistida) | Vistas y clics mezclados sin normalizar: doble atribución implícita | Definiciones de columnas y ventanas del reporte usado para decidir | high |
| 3 | Apertura que gana la atención antes del salto | La marca y la oferta aparecen tarde; la audiencia ya saltó | Primeros segundos del activo + retención temprana vs anuncios propios comparables | high |
| 4 | Formatos que cubren el inventario (incl. vertical para Shorts) | Solo horizontal: el inventario corto/vertical queda sin activo propio | Activos por formato vs ubicaciones activas de la campaña | high |
| 5 | Seguridad de marca e inventario gobernados | Sin controles de inventario ni exclusiones con decisión escrita | Ajuste de inventario, temas y ubicaciones excluidas | high |
| 6 | Presupuesto y puja acordes a madurez y volumen | Puja agresiva sin volumen de datos suficiente | Estrategia de puja + datos acumulados de la campaña | high |
| 7 | Inventario YouTube vs red separado en reportes | Presupuesto de video diluido en inventario de red sin verlo | Segmentación de red del reporte | medium |
| 8 | Conceptos materialmente distintos, no variantes cosméticas | Recortes de color vendidos como pruebas creativas | Recuento de conceptos y ganchos distintos en rotación | medium |
| 9 | Continuidad histórica de campañas migradas | Comparar gasto de una campaña original con su versión migrada | Filtros de estado (incl. pausadas y eliminadas) + nota de continuidad | medium |
| 10 | Experimentos con ventana de madurez | Decidir antes de que las conversiones maduren por el retraso | Ventana de medición + retraso de conversión documentado | medium |
| 11 | Señales de audiencia y exclusiones coherentes | Solapamiento entre públicos propios y de prospección | Configuración de audiencias + reglas de exclusión | medium |

## Notas

- YouTube es video + búsqueda subyacente: reporte la métrica que responde al objetivo
  (conversión directa o incremento de marca), no las dos a la vez como si fueran iguales.
- Cuando la respuesta directa no puede responder al objetivo (marca, consideración),
  use métodos declarados de incremento o lift; sin eso el control queda `unknown`.

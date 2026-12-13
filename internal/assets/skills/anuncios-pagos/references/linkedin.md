# LinkedIn Ads — conjunto de controles de auditoría

Adaptado en español de `linkedin-audit.md` de AgriciDaniel/claude-ads (MIT; ver `NOTICE.md`).

Regla de frescura: cualquier dato específico de la plataforma (precios, mínimos de presupuesto,
etiquetas de interfaz, versiones de API) debe citar fuente y fecha vigentes.
Ver `references/frescura-de-fuentes.md`.

Estados por control: `pass`, `fail`, `unknown`, `not_applicable`. Sin evidencia no se califica.
Severidad al confirmar: critical 5, high 3, medium 1, informational 0.

## Controles

| # | Qué verificar | Falla común | Evidencia para llamarlo hallazgo | Severidad |
|---|---|---|---|---|
| 1 | Insight Tag instalado y único | Sin tag, o duplicado: conversiones contadas dos veces | Estado del tag en la cuenta + eventos recibidos | critical |
| 2 | Metas de conversión definidas y unidas a campañas | Sin metas o metas que nadie asoció a las campañas activas | Lista de metas + asociación por campaña | critical |
| 3 | Calidad de lead rastreada hasta ventas | El CPL es la única métrica: nadie ve si los leads compran | CRM o registro propio con etapa y cierre por lead | high |
| 4 | Segmentación por cargo / empresa / senioridad precisa | Cargos demasiado específicos con audiencia mínima inservible | Tamaño de audiencia + criterio objetivo declarado | high |
| 5 | Expansión de audiencia decidida | Campaña de ABM expandida a todo el mundo por defecto | Ajuste de expansión + decisión escrita del dueño | high |
| 6 | Conversions API cuando aplica | Conversión medida solo con la etiqueta del navegador | Configuración de integración + eventos recibidos | high |
| 7 | Lead Gen Forms con integración a CRM | Formularios que capturan leads que nadie sigue | Registros de formulario vs registros en CRM | high |
| 8 | Matched Audiences con listas vigentes | Listas nunca subidas o sin refrescar desde hace mucho | Fecha de creación/actualización de la lista | medium |
| 9 | Rotación creativa definida | Creativos sin rotación planificada en audiencia B2B pequeña | Fecha de cada creativo + frecuencia observada | medium |
| 10 | Formato: video y diversidad presentes | Un solo formato en todas las campañas | Recuento de formatos activos | medium |
| 11 | Frecuencia monitoreada | Sobre-exposición en mercado pequeño con audiencia acotada | Frecuencia por ventana vs tamaño de audiencia | medium |
| 12 | Pruebas A/B con una variable | Test que cambia formato, copy y audiencia a la vez | Diseño del test + variable única declarada | medium |

## Notas

- LinkedIn vende a pocas personas: la unidad de decisión es la cuenta/empresa, no el clic.
  Reporte alcance por cuenta objetivo cuando exista lista de cuentas.
- El costo por clic de LinkedIn no se compara con otras plataformas sin normalizar objetivo,
  calidad de outcome y moneda; la comparación cruda no es hallazgo.

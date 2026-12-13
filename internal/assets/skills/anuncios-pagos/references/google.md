# Google Ads — conjunto de controles de auditoría

Adaptado en español de `google-audit.md` de AgriciDaniel/claude-ads (MIT; ver `NOTICE.md`).

Regla de frescura: cualquier dato específico de la plataforma (precios, mínimos de presupuesto,
etiquetas de interfaz, versiones de API, fechas de migración) debe citar fuente y fecha vigentes.
Ver `references/frescura-de-fuentes.md`.

Estados por control: `pass`, `fail`, `unknown`, `not_applicable`. Sin evidencia no se califica:
`unknown` reduce la cobertura y se reporta como `insufficient_evidence` bajo 60%.
Severidad al confirmar: critical 5, high 3, medium 1, informational 0.

## Controles

| # | Qué verificar | Falla común | Evidencia para llamarlo hallazgo | Severidad |
|---|---|---|---|---|
| 1 | Acciones de conversión definidas por objetivo de campaña | Campaña activa sin acción de conversión asignada | Lista de acciones de conversión de la cuenta + meta de la campaña sin mapping | critical |
| 2 | Doble conteo de conversiones | La misma venta se cuenta en dos fuentes (p. ej. etiqueta y envío servidor sin clave de deduplicación) | Reporte con conversiones > transacciones reales; duplicado verificable por fuente | critical |
| 3 | Señales de consentimiento y requisitos regionales | Tráfico regulado sin consentimiento mapeado a la medición | Configuración de consentimiento vigente + tráfico en la región afectada | critical |
| 4 | Negativas: gobierno por alcance y tipo de concordancia | Negativa auto-bloquea una palabra positiva del inventario | Inventario de negativas por alcance vs inventario positivo; cruce confirmado por concordancia | high |
| 5 | Gasto en términos de búsqueda irrelevantes | Search terms fuera del negocio consumiendo presupuesto | Reporte de search terms del mismo período con gasto significativo fuera de la oferta | high |
| 6 | Concordancia amplia con control | Amplia sin lista de negativas ni auditoría de términos reciente | Tipo de concordancia vigente + última auditoría de términos con fecha | high |
| 7 | Solapamiento Search / Performance Max | El mismo término lo sirve PMax y Search, y nadie decide el ruteo | Search term insights + campañas activas de ambos tipos + presupuesto Search limitado | high |
| 8 | Presupuesto limitado vs objetivo de puja | Sub-entrega con objetivo estricto interpretada como error de entrega | Estado de presupuesto + objetivo vigente; distinguir puja estricta de agotamiento real | medium |
| 9 | Marca vs no-marca separadas | Campañas mezcladas que inflan el costo por venta | Estructura de campañas + terms de marca dentro de campañas genéricas | medium |
| 10 | Anuncios responsivos completos | Pocos titulares/descripciones o fijado sin estrategia | Recuento de activos por anuncio y grupo | medium |
| 11 | Componentes de Calidad de anuncio | Anuncio genérico para un término específico | Componentes (CTR, relevancia, página) de las palabras críticas | medium |
| 12 | Página de destino | Carga móvil lenta o oferta que no coincide con el anuncio | Prueba de carga + correspondencia anuncio/página | medium |
| 13 | Ventana y modelo de atribución | Ventana incompatible con el ciclo de venta | Configuración vigente + decisión escrita del dueño | medium |
| 14 | Extensiones y activos | Sin sitelinks, callouts u otros activos | Recuento de activos por tipo de extensión | medium |

## Notas

- Un control condicional solo afecta el `health_score` cuando evidencia de cuenta vigente,
  economía definida por el dueño y una fuente oficial aplicable establecen la expectativa.
- La adopción de productos, accesos beta o rendimiento reportado por el proveedor no es control
  de salud: se registra como descubrimiento sin puntaje.
- Recomiende solo con evidencia observada, línea base propia, paso reversible y ventana de medición.

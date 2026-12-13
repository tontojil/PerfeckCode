# 2. Seleccion por intencion (41 tipos)

Orden de eleccion, antes de elegir tipo visual:

1. **Patron semantico de comportamiento.** Si el peso del diagrama es conducta, estado, enforcement o riesgo, elija primero un patron de `references/patrones-semanticos.md` y use su tipo visual mas cercano como gramatica de layout. Si ningun patron aplica, siga directo a esta seccion.
2. **Preset de paleta.** Si el skin por defecto de la seccion 4 no encaja en el documento (spec tecnica, slides, impresion), elija un preset de `references/paletas.md`: `blueprint`, `graphite` o `mono-print`. Los tres aseguran texto de cuerpo a 4.5:1 WCAG.
3. **Tipo visual.** Recien ahora elija entre los 41 tipos de abajo. El patron y la paleta no suben los limites: aplique el mas estricto entre el presupuesto del patron y el del tipo.

Elija por lo que quiere mostrar, no por el nombre del grafico. Si dos tipos parecen servir, elija el eje dominante y divida el resto en otro diagrama.

## Flujo y logica

| Si muestra... | Use | Limite |
|---|---|---|
| Componentes y conexiones de un sistema | Architecture | 9 nodos, 12 flechas |
| Logica de decision con ramas | Flowchart | 9 nodos, 12 flechas |
| Mensajes ordenados en el tiempo entre actores | Sequence | 5 lifelines, 1 fragmento combinado |
| Estados, transiciones y guardas | State machine | 9 nodos |
| Proceso entre areas con traspasos | Swimlane | 5 carriles |
| Pasos secuenciales con responsables y traspasos de datos | Process | 9 nodos |
| Quien hace que en cada paso de un pipeline | Data flow | 9 nodos |

## Estructura y jerarquia

| Si muestra... | Use | Limite |
|---|---|---|
| Jerarquia por contencion o alcance | Nested | 6 niveles |
| Padre e hijos | Tree | profundidad 4 |
| Personas, ownership, reporte y escalamiento | Org chart | profundidad 4, 12 nodos |
| Niveles de abstraccion apilados | Layer stack | 6 capas |
| Interseccion entre conjuntos | Venn | 3 circulos |
| Jerarquia rankeada o conversion con caida | Pyramid / funnel | 6 niveles |
| Donde corre el software: zonas, hosts, artefactos | Deployment | 3 zonas, 6 nodos, 8 rutas |
| Que depende de que, con fan-in y ciclos | Dependency graph | 9 nodos, 14 aristas, 4 rangos, 1 ciclo |

## Comparacion y posicion

| Si muestra... | Use | Limite |
|---|---|---|
| Posicion en dos ejes | Quadrant | 12 items |
| Varias entidades en 3 a 5 criterios | Radar / spider | 5 ejes, 5 series, 1 focal |
| Una serie en categorias ciclicas, angulo es categoria | Polar | 8 categorias, 1 serie |
| Comparacion por categoria | Bar chart | 8 barras |
| Total inicial llevado a total final por aportes | Waterfall | 8 barras con totales, 1 subtotal |
| Parte de un todo donde el tamano es la historia | Treemap | 8 celdas |
| Tabla cruzada donde el relleno codifica valor | Heatmap | segun grilla, maximo 8 por eje |
| Ciclo que se refuerza, el ultimo paso alimenta el primero | Loop / flywheel | 6 pasos mas hub |

## Tiempo y trabajo

| Si muestra... | Use | Limite |
|---|---|---|
| Eventos en un eje | Timeline | 9 eventos |
| Tareas y fases en calendario | Gantt | 12 tareas |
| Etapas de una experiencia y como se siente | User journey | 6 etapas, 3 filas, 2 marcas de dolor |
| Trabajo por estado con WIP y bloqueos | Kanban | 5 columnas, 12 tarjetas, 4 por columna |
| Columna vertebral narrativa cortada por releases | Story map | 5 actividades, 3 slices, 12 tarjetas |

## Datos y tendencias

| Si muestra... | Use | Limite |
|---|---|---|
| Entidades, campos y relaciones | ER / data model | 8 entidades |
| Tablas fisicas con tipos, constraints e indices | Database schema | 5 tablas, 8 columnas visibles, 6 FK |
| Tendencia continua, pendiente entre dos estados o ranking en el tiempo | Line chart | 5 series |
| Correlacion o distribucion de dos variables | Scatter plot | 30 puntos |
| Cantidad que se divide y se fusiona, el ancho es monto | Sankey | 3 etapas, 8 nodos, 12 flujos |
| Stack de datos sobre un cluster | High-Level | 9 nodos |
| Almacen por niveles con calidad y politicas | Medallion | 5 niveles |
| Topologia fuentes, nucleo y consumidores | DP integration | 9 nodos |
| Permisos por rol y componente | DP security matrix | segun matriz, maximo 8 por eje |

## Analisis y estrategia

| Si muestra... | Use | Limite |
|---|---|---|
| Causas agrupadas de un efecto observado | Fishbone | 6 espinas, 3 subcausas cada una |
| Cadena de valor contra evolucion: que construir y que comprar | Wardley map | 9 componentes, 12 enlaces, 2 flechas de movimiento |
| Clases con operaciones, herencia y composicion | UML class | 7 clases, 8 relaciones, 5 miembros por compartimento |
| Paisaje legacy por fase o departamento, el estado antes | IT current-state | 9 nodos zonificados |

Reglas de desempate:

- Si una tabla comunica lo mismo, elija la tabla.
- Si supera el presupuesto, divida en panorama y detalle. Solo la importacion fiel (`faithful`) puede pasar de 9 nodos, con zonas hasta 24 y division obligatoria sobre 24.
- Confirme el plan en un mensaje corto antes de dibujar: tipo elegido, preset de tamano y recortes por presupuesto. Si el pedido ya fija tipo, tamano y contenido, proceda y anote supuestos junto al entregable.


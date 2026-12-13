---
name: diagram-design
description: "Diagramas editoriales como HTML+SVG autocontenido: arquitectura, flujo, secuencia, estado, ER, timeline, swimlane, cuadrante, radar, loop, arbol, Venn, piramide, Gantt, Sankey, Kanban, Wardley, UML y mas. Sin sombras. Sin Mermaid generico. (diagrams, architecture, flowchart, SVG)"
---

# Diagram Design Editorial

Cree diagramas con calidad editorial como archivos HTML autocontenidos con SVG en linea. Cada diagrama usa un sistema de diseno con roles semanticos, un maximo de 1 a 2 acentos y conectores ortogonales con reglas estrictas. El resultado se abre directo en el navegador, sin build, sin JavaScript y sin imagenes externas.

Basada en `cathrynlavery/diagram-design` v2.6 (licencia MIT). Esta version la condensa, la traduce y la mejora: un archivo operativo central con dos referencias optativas (paletas y patrones semanticos), con seleccion por intencion, snippets listos y checklist ejecutable.

## Cuando usar

- Necesita explicar arquitectura, flujo de decision, secuencia temporal, estados, modelo de datos, proceso entre actores o comparacion entre opciones.
- Quiere redibujar un `.drawio`, un bloque Mermaid o un `.excalidraw` con calidad editorial para un documento, un slide o una publicacion.
- El lector aprende mas con el visual que con un parrafo bien escrito.

## Cuando NO usar

- Diagrama rapido en texto plano con unicode -> no use esta skill, use texto directo.
- Lista de elementos, antes y despues simple o tabla de 3 columnas que comunica lo mismo -> use tabla o lista.
- Diagrama de una sola forma -> escriba la frase, no dibuje.
- Antes de dibujar, responda: "El lector aprende mas con esto que con un parrafo?". Si la respuesta es no, no dibuje.

# 0. Puerta de marca (60 segundos, obligatoria en proyecto nuevo)

No envie diagramas con el skin por defecto a un proyecto con marca sin avisar.

1. Pregunte una sola vez: "Es su primer diagrama en este proyecto y la guia de estilo esta en valores por defecto. Desea personalizar? Opciones: (a) URL del sitio, (b) tokens manuales, (c) mantener el defecto."
2. Si elige (a), obtenga la pagina, extraiga paleta y fuentes, y proponga el mapeo antes de aplicar:
   - Fondo del `body` -> `paper`.
   - Texto primario -> `ink`.
   - Texto secundario -> `muted`.
   - Color de CTA o enlace mas usado -> `accent`.
   - Familia de `h1` -> titulo. Familia de `body` -> nombre de nodo. Familia de `code` -> subetiqueta.
3. Verifique contraste WCAG AA de `ink` sobre `paper`. Si un color de marca falla en 9 a 12px, proponga un ajuste y explique por que.
4. Una vez personalizado o aceptado el defecto, no vuelva a preguntar en ese proyecto.

## Salida

Un solo `.html` autocontenido: CSS embebido (solo Google Fonts como externo), SVG en linea (sin imagenes externas), estatico por defecto. JavaScript solo para controles explicitos de animacion. Rinde en cualquier navegador moderno.

## Checklist pre-salida (puerta de gusto)

Ejecute antes de entregar cualquier diagrama.

**Encaje:**

- [ ] El tipo elegido es el del eje dominante. Si la conducta pesa, elegi patron y luego tipo.
- [ ] Plan declarado: tipo, preset de tamano y recortes. Supuestos anotados si no hubo confirmacion.
- [ ] Una tabla o un parrafo no hace el mismo trabajo.
- [ ] Presupuesto cumplido o diagrama dividido en panorama y detalle.
- [ ] En importacion: formato, tamano, detalle y audiencia fijados. Bitacora lista.

**Prueba de borrado:**

- [ ] Puedo quitar algun nodo sin perder sentido?
- [ ] Puedo fusionar dos nodos que siempre viajan juntos?
- [ ] Puedo quitar alguna flecha obvia por layout?
- [ ] Puedo quitar alguna etiqueta que color o forma ya senala?

**Senal:**

- [ ] Acento en 2 elementos maximo. Si hay mas, defina el foco real.
- [ ] Leyenda cubre cada tipo usado y nada extra. Franja inferior, no flotante.
- [ ] Sin sombras, sin `rounded-2xl`, sin texto vertical, sin JetBrains Mono general.

**Tecnica:**

- [ ] SVG con `role="img"`, `aria-labelledby`, `title` primero y `desc` util, IDs con prefijo.
- [ ] Flechas antes que cajas. Tres marcadores definidos.
- [ ] Cero diagonales fuera de eje. Codos con arco r=8.
- [ ] Toda etiqueta con mascara opaca y aire de 6 a 10px. Nada sobre la linea.
- [ ] Cero traslapes. Cruces con puente. Puntos de conexion separados por 12px.
- [ ] Ninguna flecha detras de caja ajena, salvo excepcion con dashed y etiqueta visible.
- [ ] Ninguna mascara chocando con nodo posterior.
- [ ] `viewBox` con 60px extra para leyenda. Geometria en grilla de 4px.
- [ ] Nombres en sans, tecnico en mono, titulo en serif, callout en serif italica.
- [ ] Marca aplicada o defecto aceptado explicitamente.

---

## Referencias

Una sección por archivo, en el mismo orden que el documento original:

| Archivo | Leerlo cuando |
|---|---|
| `references/01-filosofia.md` | Antes de dibujar: que hace editorial un diagrama y cuando borrar. |
| `references/02-seleccion-por-intencion.md` | Elegir tipo visual: los 41 tipos con presupuestos por tabla y desempates. |
| `references/03-antipatrones.md` | Al revisar: los patrones que marcan descuido generico. |
| `references/04-sistema-de-diseno.md` | Tokens de color por rol, tratamiento por tipo de nodo y tipografia. |
| `references/05-primitivas-svg.md` | Snippets SVG listos: fondo, flechas, caja de nodo, etiquetas y leyenda. |
| `references/06-reglas-de-conectores.md` | Las 6 reglas no negociables de conectores. |
| `references/07-layout-y-pagina.md` | Grilla de 4px y estructura HTML de la pagina. |
| `references/08-accesibilidad.md` | Contrato SVG de accesibilidad (role, title, desc, IDs con prefijo). |
| `references/09-importar-y-exportar.md` | Redibujar draw.io/Mermaid/Excalidraw y exportar a SVG/PNG. |
| `references/10-tipos-esenciales.md` | Ejemplos minimos HTML+SVG de architecture, flowchart, sequence y ER. |
| `references/11-anexo-referencias.md` | Fuentes oficiales y checklist del anexo 2026. |

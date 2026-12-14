# Formato del documento — Especificaciones exactas

Pagina, colores institucionales, tipografia, portada, header, footer y tablas. `SKILL.md` define las reglas criticas; esta referencia da los valores exactos que `template.py` aplica.

## Formato del documento — Especificaciones EXACTAS

### Pagina

| Propiedad | Valor |
|---|---|
| Tamano | US Letter (8.5 × 11") |
| Margenes | 2.50 cm todos |
| Header distancia | 0.79 cm |
| Footer distancia | 0.96 cm |
| Orientacion | Portrait |
| Primera pagina | `titlePg` (sin header/footer estandar) |

### Colores institucionales INACAP

| Constante | Hex | Uso |
|---|---|---|
| `INACAP_RED` | `#ed1c24` | Rojo corporativo base |
| `INACAP_DARK` | `#231f20` | Negro corporativo base |
| `COVER_TITLE` | `#C00000` | Titulo en portada |
| `COVER_SUBTITLE` | `#4C4C4C` | Subtitulo, lineas institucionales |
| `COVER_META` | `#404040` | Profesor, integrantes, sede |
| `COVER_DATE` | `#606060` | Fecha de entrega |
| `HEADING1` | `#231f20` | Heading 1 (negro corporativo) |
| `HEADING2` | `#ed1c24` | Heading 2 (rojo INACAP) |
| `HEADING3` | `#404040` | Heading 3 (gris oscuro) |
| `TABLE_HEADER_BG` | `#231f20` | Fondo cabecera tabla |
| `TABLE_HEADER_TEXT` | `#FFFFFF` | Texto cabecera tabla |
| `TABLE_BORDER` | `#BFBFBF` | Bordes de tabla |
| `ROW_ALT_A` | `#FFFFFF` | Fila tabla — blanca |
| `ROW_ALT_B` | `#E7E6E6` | Fila tabla — gris alternada |
| `DIVIDER_RED` | `#ed1c24` | Lineas divisorias |
| `FOOTER_TEXT` | `#666666` | Texto footer |
| `FIGURE_GRAY` | `#595959` | Pie de figura |

**NUNCA usar azules (#1F4E79, #2E74B5, #4472C4) ni verdes. Solo rojo INACAP, negro corporativo, grises y blanco.**

### Tipografia v4 (reglas institucionales INACAP)

**UNICA fuente: Arial**. Interlineado: 1.0 (sencillo) para todo.

| Elemento | Pt | Bold | Color | Alineacion |
|---|---|---|---|---|
| Titulo portada | 16 | Si | `#C00000` | Centro |
| Subtitulo portada | 14 | No | `#4C4C4C` | Centro |
| Profesor | 12 | No | `#404040` | Centro |
| Integrantes | 12 | No | `#404040` | Centro |
| Fecha | 12 | No | `#606060` | Centro |
| Sede | 12 | No | `#404040` | Centro |
| Heading 1 | 14 | Si | `#231f20` | Izquierda |
| Heading 2 | 12 | Si | `#ed1c24` | Izquierda |
| Heading 3 | 12 | Si | `#404040` | Izquierda |
| Heading 4 | 11 | Si | `#404040` | Izquierda |
| Heading 5 | 11 | Si | `#000000` | Izquierda |
| Heading 6 | 11 | Si | `#000000` | Izquierda |
| Body / Normal | 11 | No | `#000000` | Justificado |
| Footer | 10 | No | `#666666` | — |
| Tabla header | 11 | Si | `#FFFFFF` | Centro |
| Tabla datos | 11 | No | `#000000` | Izquierda |
| Bullet points | 11 | No | `#000000` | Justificado |
| Pie de figura | 9 | No (italic) | `#595959` | Centro |

### Heading 1 — con linea divisoria

- 14pt bold `#231f20`
- Borde inferior: single, sz=8, color=`#ed1c24`, space=4
- SpaceBefore=Pt(12), SpaceAfter=Pt(4)

### Portada

Estructura vertical (gold standard validado por usuario):

```
[cover_banner_wide.png — full-width en header de seccion 1, 22.46cm ancho]

(12 lineas en blanco)

TITULO — 16pt bold #C00000 centro
Subtitulo (si hay) — 14pt #4C4C4C centro

(1 linea)

Profesor — 12pt #404040 centro

(1 linea)

Integrante 1 — 12pt #404040 centro
Integrante 2 — 12pt #404040 centro
...

(1 linea)

Fecha — 12pt #606060 centro

(1 linea)

Sede — 12pt #404040 centro
```

Sin labels ("Profesor:", "Integrantes:"). Solo los valores. Sin linea divisoria.

### Header (paginas 2+)

- Logo `inacap_logo.png` a la izquierda, **8.31 cm** ancho
- Linea divisoria inferior: single, sz=6, color=`#ed1c24`, space=4

### Footer (paginas 2+)

- Borde superior: single, sz=4, color=`#BFBFBF`, space=4
- Texto: `"Asignatura."` izquierda, 10pt, `#666666`
- Numero de pagina: derecha via PAGE field

### Tablas

```
┌──────────────────────────────────────┐
│  Header Col 1  │  Header Col 2  │... │ ← #231f20 bg, blanco 11pt bold
├──────────────────────────────────────┤
│  dato 1        │  dato 2        │... │ ← #FFFFFF bg (fila 0)
├──────────────────────────────────────┤
│  dato 3        │  dato 4        │... │ ← #E7E6E6 bg (fila 1)
├──────────────────────────────────────┤
│  dato 5        │  dato 6        │... │ ← #FFFFFF bg (fila 2)
└──────────────────────────────────────┘
```

- 6 bordes: single, sz=4, color=`#BFBFBF`
- Header: `#231f20` bg, texto blanco 11pt bold centrado
- Filas: alternancia `#FFFFFF` / `#E7E6E6`
- Texto celdas: 11pt Arial

---


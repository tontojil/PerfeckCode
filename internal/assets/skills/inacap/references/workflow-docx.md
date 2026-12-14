# Workflow DOCX, API y assets

Patron de uso de `template.py`, API completa, TOC, imagenes, citas APA en codigo, assets y repositorios. Abra esta referencia al generar el DOCX.

## Workflow DOCX

### Dependencias

```bash
pip install python-docx
```

### Patron de uso

```python
import sys, os
sys.path.insert(0, os.path.expanduser("~/.claude/skills/inacap"))
from template import create_doc, heading, body, section, table, page_break, figure, save

doc = create_doc(
    carrera="Ingenieria en Informatica",
    asignatura="Aseguramiento de Calidad",
    titulo="Titulo del Informe",
    profesor="Nombre Profesor",
    integrantes=["Persona 1", "Persona 2"],
    fecha="Mayo 2026",
    sede="INACAP Santiago Centro",
)

section(doc, "1. Introduccion", [
    "Parrafo 1...",
    "Parrafo 2...",
], level=1)

section(doc, "2.1 Sub-seccion", [
    "Parrafo 1...",
], level=2)

table(doc, ["Col A", "Col B"], [
    ["v1", "v2"],
    ["v3", "v4"],
])

save(doc, "/ruta/output.docx")
```

### API completa

| Funcion | Descripcion |
|---|---|
| `create_doc(carrera, asignatura, titulo, profesor, integrantes, fecha, sede, subtitulo="")` | Crea documento con portada y headers |
| `insert_toc(doc, levels=3)` | Inserta campo de Tabla de Contenido (actualizar con F9 en Word) |
| `heading(doc, text, level=1)` | Heading jerarquico (1-6) |
| `body(doc, text)` | Parrafo justificado 11pt con spacing |
| `section(doc, title, paragraphs, level=1)` | heading + n parrafos body |
| `bullet(doc, text)` | Bullet point 11pt |
| `bullets(doc, items)` | Lista de bullets |
| `sub_heading(doc, text, color="red")` | Sub-heading coloreado (red/dark) |
| `image(doc, path, width_cm=None, description=None, number=None)` | Inserta imagen centrada con pie de figura opcional |
| `table(doc, headers, rows, col_widths=None)` | Tabla formato INACAP |
| `page_break(doc)` | Salto de pagina |
| `figure(doc, number, description)` | Pie de figura 9pt italic |
| `cite_apa(authors, year, page=None)` | Cita parentetica APA 7. Usa "&" entre autores. Retorna string |
| `cite_apa_narrative(authors, year, page=None)` | Cita narrativa APA 7. Usa "y" entre autores. Retorna string |
| `reference_book(doc, author, year, title, publisher, edition=None)` | Referencia APA 7ma: libro |
| `reference_book_chapter(doc, author, year, chapter_title, editor, book_title, pages, publisher, edition=None)` | Referencia APA 7ma: capitulo de libro |
| `reference_article(doc, author, year, title, journal, volume, issue=None, pages=None, doi=None)` | Referencia APA 7ma: articulo |
| `reference_website(doc, author, year, title, site, url)` | Referencia APA 7ma: pagina web |
| `save(doc, filepath)` | Guardar .docx |

---

## Uso de nuevas funciones

### Tabla de Contenido

Llamar `insert_toc(doc)` justo despues de `create_doc()`. Inserta UNICAMENTE el campo automatico de Word con `TOC \o "1-3" \h \z \u`. Usa Heading 1, Heading 2 y Heading 3 reales en el cuerpo. Al abrir vaya a Referencias > Actualizar tabla y el indice se rellena solo. No se genera lista manual.

```python
doc = create_doc(...)
insert_toc(doc)  # solo campo automatico
section(doc, "1. Introduccion", [...])  # Heading 1 real
```

### Imagenes

```python
image(doc, "diagrama.png", width_cm=14, description="Arquitectura del sistema", number=1)
# Genera: imagen centrada + "Figura 1: Arquitectura del sistema" abajo
```

### Citas APA 7ma

`cite_apa()` retorna string para intercalar en parrafos (parentetica, usa "&"):

```python
body(doc, f"La calidad del software es fundamental {cite_apa('Pressman', 2020)}.")
body(doc, f"Estudios recientes {cite_apa(['Sommerville', 'Sawyer'], 2022, page=156)} confirman...")
```

`cite_apa_narrative()` para citas narrativas (autor como parte de la oracion, usa "y"):

```python
body(doc, f"Segun {cite_apa_narrative('Pressman', 2020)}, la calidad es fundamental.")
body(doc, f"{cite_apa_narrative(['Sommerville', 'Sawyer'], 2022)} plantean que...")
```

Referencias al final del documento:

```python
heading(doc, "Referencias Bibliograficas", level=1)
reference_book(doc, "Pressman, R.", 2020,
    "Software Engineering: A Practitioner's Approach",
    "McGraw-Hill", edition="9")
reference_article(doc, "Sommerville, I. y Sawyer, P.", 2022,
    "Requirements Engineering: Current Practices", "IEEE Software", "39",
    issue="3", pages="22-31", doi="10.1109/MS.2022.3172917")
reference_book_chapter(doc, "Fernandez, M.", 2021,
    "Calidad en equipos agiles", "Garcia, L. (Ed.)",
    "Ingenieria de Software Moderna", "45-67", "McGraw-Hill")
reference_website(doc, "ISO", 2011,
    "ISO 25010: Systems and software Quality Requirements and Evaluation",
    "ISO", "https://www.iso.org/standard/35733.html")
```

---


## Assets

Ubicacion: `~/.claude/skills/inacap/assets/`

| Archivo | Uso | Ancho |
|---|---|---|
| `inacap_logo.png` | Header paginas 2+ y banner portada | 8.31 cm / 22.46 cm |
| `cover_banner_wide.png` | Header de seccion portada | 22.46 cm |

---


## Repositorios

- Generacion DOCX: https://github.com/python-openxml/python-docx - crear y modificar documentos Word con Python, base de `template.py` en esta skill.

## Ejemplo minimo

```python
from docx import Document
doc = Document()
doc.add_heading("Informe INACAP", level=1)

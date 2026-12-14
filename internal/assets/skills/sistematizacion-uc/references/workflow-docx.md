# Workflow DOCX y ejemplo minimo

Uso de `template_uc.py`, API y ejemplo minimo de documento UC. Abra esta referencia al generar el DOCX.

## Workflow DOCX

Herramienta principal: `python-docx`. Repositorio oficial: https://github.com/python-openxml/python-docx

```bash
pip install python-docx
```

```python
import sys, os
sys.path.insert(0, os.path.expanduser("~/.claude/skills/sistematizacion-uc"))
# o ruta repo: skills/sistematizacion-uc
from template_uc import create_doc, heading, body, section, table, page_break, save

doc = create_doc(
    universidad="Pontificia Universidad Catolica de Chile",
    escuela="Escuela de Trabajo Social",
    titulo="Sistematizacion ... Centro ...",
    autora="Nombre Autora",
    docente_guia="Nombre Docente",
    centro="Nombre Centro / Comuna",
    fecha="Septiembre 2026",
)
section(doc, "Introduccion", ["Parrafo 1..."], level=1)
table(doc, ["Col A", "Col B"], [["v1", "v2"]])
save(doc, "/ruta/output.docx")
```

API: `create_doc`, `heading`, `body`, `section`, `bullet`, `bullets`, `table`, `page_break`, `cite_apa`, `reference_*`, `save` (igual que inacap, con colores UC).

## Ejemplo mínimo

Documento UC mínimo con portada, sección y tabla:

```python
from template_uc import create_doc, section, table, save

doc = create_doc(
    universidad="Pontificia Universidad Catolica de Chile",
    escuela="Escuela de Trabajo Social",
    titulo="Sistematizacion Centro Diurno Comunitario",
    autora="Nombre Autora",
    docente_guia="Nombre Docente",
    centro="Centro / Comuna",
    fecha="Septiembre 2026",
)
section(doc, "Introduccion", ["Este documento presenta el objeto, el eje y los objetivos."], level=1)
table(doc, ["Categoria", "Evidencia"], [["Participacion", "DC-01"]])
save(doc, "/ruta/output.docx")
```

Verifique portada UC, margenes 2.54 cm, interlineado 1.5 y citas APA 7 antes de entregar.


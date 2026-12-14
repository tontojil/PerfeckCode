# Workflow DOCX y repositorios

Formato neutro vs INACAP, codigo de ejemplo con `template.py`, reconstruccion de indices al final y repositorios de referencia. Abra esta referencia al generar el DOCX.

## 12. Workflow DOCX

Contenido con esta metodologia. Formato segun pedido:

- Formato neutro universal: `informe-maestro/template.py` (create_doc, heading, body, cierre, tabla_maestra, figura_pie, save).
- Formato INACAP obligatorio: contenido de esta skill volcado con `inacap/template.py` (Arial, rojo #ed1c24, portada con banner, header con logo).
- Conversion a PDF: `pandoc` o Word con indice actualizado con F9.
- Reconstruccion obligatoria al final: despues de escribir todo, usted corre un script que escanea H1/H2 y titulos "Tabla N." y "Figura N." reales y reescribe el estatico. Nunca entrega el estatico hardcodeado del inicio sin reconstruir. Referencia: `gen50_final.py` (formatea 69 tablas a INACAP, agrega linea roja a H1, repone Tabla 70, agrega CAPM/WACC/VAN/TIR/PRI y suplemento 47 a 72).

```python
import sys, os
sys.path.insert(0, os.path.expanduser("~/.claude/skills/informe-maestro"))
from template import create_doc, heading, body, cierre, tabla_maestra, save
doc = create_doc(titulo="Titulo", autores=["Nombre 1"], asignatura="Asignatura FGIE03", docente="Docente", fecha="13 de octubre de 2026")
heading(doc, "1. Introduccion", level=1)
body(doc, "Parrafo de apertura...")
tabla_maestra(doc, numero=1, titulo="Evidencias disponibles y estado.", headers=["Registro","Contenido","Estado"], rows=[["D1","Portafolio EVA1","Realizado"]], fuente="Elaboracion propia a partir de los materiales del equipo.")
cierre(doc, "Con el diagnostico definido, el siguiente capitulo desarrolla los requerimientos.")
save(doc, "/ruta/Informe_Tema_v1.docx")
```


## Repositorios

- Generacion DOCX: https://github.com/python-openxml/python-docx - crear y modificar documentos Word con Python, base de `template.py` en esta skill.
- Conversion de documentos: https://github.com/jgm/pandoc - convertidor universal de marcado para pasar entre Markdown, DOCX, PDF y otros formatos.
- Fuentes oficiales: https://apastyle.apa.org/ y https://digital.inacap.cl/documentos/biblioteca/Norma_APA_7ma_ed_v2.pdf - guia APA 7ma edicion para citas y referencias.

## Ejemplo minimo

```python
from docx import Document
doc = Document()
doc.add_heading("1. Introduccion", level=1)
doc.add_paragraph("Apertura con objetivo y alcance del informe.")
doc.add_table(rows=2, cols=3)
doc.save("informe_maestro.docx")
```

## Mecánica de generación

1. Escribe el contenido en un JSON con el esquema del final: claves generales,
   portada y lista de secciones con sus bloques.
2. Copia el script `gen.py` incluido en esta skill (`~/.claude/skills/informe-abpro/gen.py`, también reproducido al final) a `gen.py` en la carpeta del informe.
3. Ejecútalo:
   ```bash
   python3 gen.py contenido.json informe.docx /ruta/a/la_plantilla.docx
   ```
   Hace varias pasadas: genera, convierte a PDF, lee en qué página quedó cada
   título y reescribe el índice. Verás `pasada 1`, `pasada 2` y `OK ->`.
4. Valida contra la plantilla original con el validador de la skill `docx` integrada:
   ```bash
   python3 ~/.claude/skills/docx/scripts/office/validate.py informe.docx --original plantilla.docx
   ```
   Debe decir `All validations PASSED!`. Si no, el archivo puede abrirse como corrupto en Word: no lo entregues sin arreglarlo.
5. Renderiza y **míralo**: portada, índice y una página con tabla y otra con
   figura. El script ya renderiza en un directorio nuevo cada vez, porque
   LibreOffice no sobrescribe un PDF existente y estarías mirando un render
   viejo.
6. Deja el documento en la carpeta de salida e informa la ruta completa al usuario (junto con el mapa de cobertura y verificación).

### Esquema del JSON

```json
{
  "apa": true,
  "sin_numeracion": false,
  "pagina_arriba": false,
  "ref_doble": true,
  "portada": {
    "titulo":      "Nombre del trabajo",
    "subtitulo":   "Evaluación N° 1 — E-Commerce",
    "asignatura":  "E-Commerce",
    "seccion":     "ATEP01",
    "academico":   "Nombre del académico guía",
    "integrantes": ["Nombre 1", "Nombre 2"],
    "fecha":       "Septiembre de 2026",
    "pie":         "Área — Carrera"
  },
  "secciones": [
    {"titulo": "Resumen Ejecutivo", "bloques": [ {"tipo": "parrafo", "texto": "..."} ]}
  ]
}
```

- **`secciones` lleva tantas como pida la rúbrica, ni una más.** Los títulos
  son los del encargo, sin numeración escrita: Word la pone sola (I., II., …).
- **`titulo` va en UNA línea**; si es largo, acórtalo. El rótulo de la
  evaluación (por ejemplo «Evaluación N° 1») va en `subtitulo`.
- **`subtitulo`** es opcional: si no se entrega, el texto «SUBTITULO» de la
  plantilla se borra.
- **`sin_numeracion: true`** elimina los números romanos de las secciones
  principales, para cuando la rúbrica pide títulos limpios. Las subsecciones
  conservan su 2.1, 2.1.1.
- **`pagina_arriba: true`** sube el número de página al encabezado (APA
  estricto); por defecto queda en el pie, donde lo trae la plantilla.
- **`ref_doble: false`** deja las referencias a espacio simple.
- **`pie`** reemplaza el «Desarrollo del Proyecto de Título» del pie de página
  por el área académica y la carrera.

### Bloques disponibles

`parrafo` (admite `**negrita**` y `*cursiva*`), `bullets`, `numeros`,
`sub` (2.1), `subsub` (2.1.1), `subsubsub` (2.1.1.1), `referencia`,
`imagen` (PNG; claves `ruta`, `ancho_cm` y `titulo` opcional para la leyenda
«Figura N.») y `tabla` (claves `rotulo`, `titulo`, `columnas`, `filas`,
`nota` y, si hace falta, `ancho`). **Los anchos deben sumar el ancho útil de
la plantilla: 9404 twips (9360 con márgenes APA)**; si suman más, el script
los reescala.


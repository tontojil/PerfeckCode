---
name: "informe-abpro"
description: "Redacta informes académicos y de proyecto en .docx sobre la plantilla institucional INACAP guía ABPro (portada, títulos I., II., índice automático), con APA 7 en citas, referencias, tablas, márgenes y paginación. El documento de la evaluación (rúbrica, pauta o encargo) manda sobre el contenido y la estructura; la plantilla solo presta la forma visual. Mapea cada criterio evaluable a una sección, crea las que falten, elimina las que no apliquen y verifica la cobertura antes de entregar. (ABPro, plantilla INACAP, informe académico, APA 7, DOCX)"
---

# Informe académico sobre la plantilla institucional ABPro

Genera el informe como `.docx` partiendo de la plantilla institucional del
curso (guía ABPro), que aporta portada, membrete, estilos, numeración e
índice. **La estructura y el contenido no salen de la plantilla: salen del
documento de la evaluación.** Y las citas, las referencias y las tablas
siguen APA 7.

**La plantilla no viaja dentro de esta skill.** Al comenzar, si no está en la
carpeta de trabajo, pídesela al usuario por chat (cualquier `*plantilla*.docx`
del curso) y pásale su ruta al generador como tercer argumento. Deja una copia
de `gen.py` en la carpeta del informe: la próxima iteración parte de ahí.

## Regla de oro: dos insumos, dos funciones

Este es el error que hay que evitar. La plantilla NO es un cuestionario de
huecos que se rellenan. Es un molde de forma. Lo que se escribe dentro lo
decide la evaluación.

| Insumo | Qué manda | Qué NO se toma de ahí |
|---|---|---|
| **Documento de la evaluación** (rúbrica, pauta, encargo, instrucciones del docente) | El **contenido** y la **estructura**: qué secciones hacen falta, qué se evalúa, con qué peso, con qué límites | — |
| **Plantilla institucional** | La **forma**: portada y membrete, jerarquía de encabezados, tono formal, uso de tablas, nivel de detalle, extensión si el encargo no la fija | **Su contenido temático. Jamás.** |
| **Skill `estilo-informes`** | La manera de escribir del usuario: voz impersonal, justificación, tablas, formato de cifras | — |

La plantilla trae secciones de ejemplo (Introducción, Desarrollo,
Conclusiones, Referencias bibliográficas): son relleno que se reemplaza por
las que pida la rúbrica, en el orden que la rúbrica fije. Un informe que
repita el esqueleto de ejemplo, o peor, su tema, está mal aunque el formato
sea perfecto.

Si el usuario pide explícitamente conservar las secciones del informe de
referencia —porque su profesor acepta ese formato— hazlo, pero dilo antes de
generar y no lo hagas por defecto.

## Antes de entregar

1. ¿El mapa de cobertura está completo y sin criterios huérfanos?
2. ¿Quedó alguna sección heredada que no responde a ningún criterio?
3. ¿Se coló contenido temático del informe de referencia?
4. ¿Cada cita del texto está en la bibliografía y al revés?
5. ¿Se respeta el límite de páginas y el formato que pide el encargo?
6. ¿La validación del `.docx` pasa sin errores?
7. ¿Revisaste el render, y no un PDF viejo?
8. ¿La portada está completa y sin placeholders («TITULO A IMPLEMENTAR»,
   «SUBTITULO», campos vacíos)?
9. ¿El pie de página dice el área académica y la carrera?
10. ¿Las referencias quedaron con sangría francesa y a doble espacio?
11. ¿Dijiste al usuario qué asumiste, qué eliminaste y qué quedó sin cubrir?

## Referencias

El resto de la skill vive en `references/`, una sección por archivo:

| Archivo | Leerlo cuando |
|---|---|
| `references/01-fase-1-extraccion-criterios.md` | Se inicia un informe: identificar los documentos y extraer criterios evaluables, límites y datos de portada. |
| `references/02-fase-2-mapa-cobertura.md` | Antes de redactar: el mapa criterio → sección y las reglas de adaptación de la estructura. |
| `references/03-fase-3-redaccion.md` | Al redactar: los rasgos del estilo `estilo-informes` que se aplican íntegros. |
| `references/04-apa-7.md` | Citas, referencias, tablas, márgenes y paginación en APA 7, y lo que no aplica con la plantilla. |
| `references/05-fase-4-verificacion-cobertura.md` | Verificación de cobertura criterio por criterio antes de entregar. |
| `references/06-mecanica-de-generacion.md` | Ejecución: JSON de contenido, `gen.py`, validación del `.docx` y render. |
| `references/07-notas-tecnicas.md` | Portada, numeración, índice TOC y trampas del XML de la plantilla. |
| `references/08-script-del-generador.md` | Código completo de `gen.py`, reproducido para copiarlo a la carpeta del informe. |

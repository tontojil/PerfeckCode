## Notas técnicas

Cinco cosas de la plantilla que no se ven a simple vista. Están resueltas en
el script; esto es para no volver a tropezar:

- **La portada es un solo párrafo con dos cuadros de texto flotantes**: uno
  con el título y el subtítulo, otro con los datos (asignatura, sección,
  académico, integrantes, fecha). Los campos se localizan por su texto exacto
  («TITULO A IMPLEMENTAR», «SUBTITULO», «Asignatura:», «Sección:»,
  «Académico guía:», «Integrantes del equipo:», «Fecha de entrega») y se
  reconstruyen conservando el formato: etiqueta en negrita, valor en redonda.
- **La numeración de secciones (I., II., …) viene del estilo Título1 de
  fábrica** (numId 5); no se toca. Las subsecciones usan un `abstractNum` por
  sección cuyo contador de nivel 0 arranca en el número de sección —la sección
  1 también lo lleva—, y de ahí salen «2.1» y «5.1.1».
- **El tabulador tras el número salta al primer tope mayor que la etiqueta, y
  los topes del párrafo y de su estilo se combinan.** Subtitulo1 traía un tope
  en 709 twips que pegaba el número al texto («2.1.Listas»), y TDC2/TDC3 no
  tenían tope izquierdo, así que el número del índice saltaba al punto de
  página y la línea salía plagada de puntos. `patch_estilos` lo corrige.
- **El índice es un campo TOC real** con campos PAGEREF anidados: al
  reemplazarlo hay que contar la profundidad de `fldChar` en vez de cortar en
  el primer `end`. Queda marcado `dirty`, así que Word recalcula las páginas
  al abrir; igual el script las precalcula con LibreOffice en dos o tres
  pasadas.
- **Encabezados y pies van por rol** (sección única con `titlePg`): la primera
  página lleva el membrete grande con el área y no lleva número; las
  interiores llevan el logo arriba a la derecha, el texto de área/carrera en
  el pie, el número de página dentro de un `sdt` y la barra roja ancorada a la
  página.

Y tres trampas del XML ya resueltas: dentro de `<w:pPr>` el esquema manda
`<w:spacing>` antes de `<w:jc>` y `<w:tabs>` después de `<w:numPr>` (el
validador lo pilla); los `findall` de párrafos no anidan, así que los matches
truncados de la portada (cuadros de texto anidados) se descartan con
`es_para_completo` antes de reemplazar, o se corrompe el documento; y las
imágenes PNG se insertan con una relación `rIdFigN` nueva y su copia en
`media/figuraN.png`.


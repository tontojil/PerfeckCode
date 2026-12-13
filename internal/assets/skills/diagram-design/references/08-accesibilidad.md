# 8. Accesibilidad (contrato SVG)

Todo SVG de diagrama lleva:

1. `role="img"` y `aria-labelledby` hacia su `title` y `desc`.
2. `title` como primer hijo del `svg`, antes de `defs`.
3. IDs con prefijo por diagrama y variante: `<slug>-title` y `<slug>-desc`. IDs desnudos `title` o `desc` estan prohibidos: dos diagramas en una pagina colisionarian.
4. `title` corto, unas 60 letras, cercano al H1.
5. `desc` en una frase que describe el contenido, no la geometria. Ejemplo bueno: "Org chart con un centro que deriva trabajo a agentes especialistas y duenos de escalamiento." Ejemplo malo: "Una caja arriba con cinco cajas abajo."
6. SVG puramente decorativo lleva `aria-hidden="true"`.


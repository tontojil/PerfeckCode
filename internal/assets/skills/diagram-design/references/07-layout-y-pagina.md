# 7. Layout y pagina

## Grilla de 4px

Geometria estructural divisible por 4: origenes, anchos, altos, gaps y padding. Fuera de grilla por diseno: tamanos de tipo, radios, posiciones derivadas de datos, baselines, marcadores, offsets `.5` para nitidez de 1px, anchos de trazo, opacidades y patron de puntos.

| Categoria | Valores permitidos |
|---|---|
| Ancho y alto de nodo | 80, 96, 112, 120, 128, 140, 144, 160, 180, 200, 240, 320 |
| Gap entre nodos | 20, 24, 32, 40, 48 |
| Padding interno | 8, 12, 16 |
| Radio de borde | 4, 6, 8 |

## Estructura HTML

1. Header: eyebrow en mono, titulo en serif, subtitulo opcional en sans muted.
2. Contenedor del diagrama: por defecto limpio y sin borde, el SVG va directo sobre el papel. Variante enmarcada opcional para layouts con muchas cards: fondo `paper-2`, borde `rule` de 1px, radio 8px, padding 1.5rem y scroll horizontal.
3. Tarjetas resumen: grilla de 2 a 3 columnas con anchos variados, por ejemplo `1.1fr 1fr 0.9fr`. Nunca 3 iguales por defecto.
4. Footer: colofon en mono muted con hairline superior.

Tarjeta resumen:

```html
<div class="card">
  <p class="eyebrow">SECTION LABEL</p>
  <div class="card-header">
    <span class="card-dot coral"></span>
    <h3>Card Title</h3>
  </div>
  <ul><li>Item</li></ul>
</div>
```

Reglas: fondo `#ffffff`, borde `1px solid rgba(45,49,66,0.12)`, radio 6px, padding 1.25rem, sin `box-shadow`. Puntos de 7px: ink, muted, coral, link y soft.


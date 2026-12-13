# 5. Primitivas SVG (copie y adapte)

## Fondo

Por defecto: papel limpio, sin patron. Una sola forma sin contenedor secundario.

```svg
<rect width="100%" height="100%" fill="#f5f5f5"/>
```

Variante punteada opcional, solo para hero editorial en pagina dedicada. Nunca dentro de slides, cards o paginas de producto.

```svg
<defs>
  <pattern id="dots" width="22" height="22" patternUnits="userSpaceOnUse">
    <circle cx="1" cy="1" r="0.9" fill="rgba(45,49,66,0.10)"/>
  </pattern>
</defs>
<rect width="100%" height="100%" fill="#f5f5f5"/>
<rect width="100%" height="100%" fill="url(#dots)" opacity="0.6"/>
```

## Flechas (defina las tres siempre, dibuje flechas antes que cajas)

```svg
<marker id="arrow" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto">
  <polygon points="0 0, 8 3, 0 6" fill="#4f5d75"/>
</marker>
<marker id="arrow-accent" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto">
  <polygon points="0 0, 8 3, 0 6" fill="#eb6c36"/>
</marker>
<marker id="arrow-link" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto">
  <polygon points="0 0, 8 3, 0 6" fill="#2e5aa8"/>
</marker>
```

| Flecha | Trazo | Cuando |
|---|---|---|
| Por defecto | `muted` | Interna, generica |
| Accent | coral | Primaria o titular |
| Link | azul | HTTP, API, sistemas externos |
| Dashed `5,4` | cualquier color | Opcional, pasiva, retorno, async |

## Caja de nodo (patron completo)

```svg
<!-- 1. Mascara opaca: evita que flechas sangren bajo rellenos transparentes -->
<rect x="X" y="Y" width="W" height="H" rx="6" fill="#f5f5f5"/>
<!-- 2. Caja con estilo -->
<rect x="X" y="Y" width="W" height="H" rx="6" fill="FILL" stroke="STROKE" stroke-width="1"/>
<!-- 3. Tag rectangular (rx=2, nunca pill) -->
<rect x="X+8" y="Y+6" width="28" height="12" rx="2" fill="transparent" stroke="STROKE@0.40" stroke-width="0.8"/>
<text x="X+22" y="Y+15" fill="STROKE@0.8" font-size="7" font-family="'Geist Mono', monospace"
      text-anchor="middle" letter-spacing="0.08em">API</text>
<!-- 4. Nombre (sans legible) -->
<text x="CX" y="CY+2" fill="#2d3142" font-size="12" font-weight="600"
      font-family="'Geist', sans-serif" text-anchor="middle">Node Name</text>
<!-- 5. Subetiqueta tecnica (mono) -->
<text x="CX" y="CY+18" fill="#4f5d75" font-size="9"
      font-family="'Geist Mono', monospace" text-anchor="middle">tech:port</text>
```

## Etiqueta de flecha (siempre con mascara y con aire)

Maximo 14 caracteres, mayusculas, centrada en el punto medio del segmento. La mascara va 14px sobre la flecha: 8px de texto mas 6px de aire minimo. Nunca sobre la linea, nunca vertical.

```svg
<rect x="MID_X-18" y="ARROW_Y-20" width="36" height="12" rx="2" fill="#f5f5f5"/>
<text x="MID_X" y="ARROW_Y-11" fill="#7a8399" font-size="8"
      font-family="'Geist Mono', monospace" text-anchor="middle" letter-spacing="0.06em">WRITE</text>
```

En segmentos verticales, la etiqueta va al costado con el mismo aire de 6 a 10px.

## Leyenda (franja horizontal al pie, nunca flotante)

```svg
<line x1="30" y1="LEGEND_Y-8" x2="VIEWBOX_W-30" y2="LEGEND_Y-8"
      stroke="rgba(45,49,66,0.10)" stroke-width="0.8"/>
<text x="30" y="LEGEND_Y+8" fill="#4f5d75" font-size="8" font-family="'Geist Mono', monospace"
      letter-spacing="0.14em">LEGEND</text>
```

Expanda el `viewBox` unos 60px para la franja. Items en fila horizontal cada 160px aprox. La leyenda cubre cada tipo usado y nada mas.


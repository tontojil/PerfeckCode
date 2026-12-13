# 4. Sistema de diseno (tokens)

Toda referencia a color usa rol semantico, nunca hex directo en la logica. Para cambiar el skin, cambie los valores de esta tabla.

| Rol | Proposito | Claro (defecto) | Oscuro |
|---|---|---|---|
| `paper` | Fondo de pagina, relleno base | `#f5f5f5` | `#2d3142` |
| `paper-2` | Contenedor, relleno secundario | `#ececec` | `#393e53` |
| `ink` | Texto primario, trazo primario | `#2d3142` | `#f5f5f5` |
| `muted` | Texto secundario, flecha por defecto | `#4f5d75` | `#bfc0c0` |
| `soft` | Subetiquetas, bordes suaves | `#7a8399` | `#8e98ac` |
| `rule` | Bordes hairline | `rgba(45,49,66,0.12)` | `rgba(245,245,245,0.12)` |
| `rule-solid` | Bordes fuertes, baselines | `#bfc0c0` | `rgba(191,192,192,0.25)` |
| `accent` | Foco, maximo 1 a 2 por diagrama | `#eb6c36` | `#f08a59` |
| `accent-tint` | Relleno de cajas con borde accent | `rgba(235,108,54,0.08)` | `rgba(240,138,89,0.10)` |
| `link` | Llamadas HTTP o API, flechas externas | `#2e5aa8` | `#6a95d8` |

Tratamiento por tipo de nodo:

| Tipo | Relleno | Borde |
|---|---|---|
| Focal (1 a 2 max) | `accent-tint` | `accent` |
| Backend, API o paso | blanco `#ffffff` | `ink` |
| Store o estado | `ink` al 5% | `muted` |
| Externo o nube | `ink` al 3% | `ink` al 30% |
| Entrada o usuario | `muted` al 10% | `soft` |
| Opcional o async | `ink` al 2% | `ink` al 20% en dashed `4,3` |
| Seguridad o frontera | `accent` al 5% | `accent` al 50% en dashed `4,4` |

## Tipografia

| Rol | Familia | Tamano | Uso |
|---|---|---|---|
| Titulo | Instrument Serif | 1.75rem, 400 | Solo H1 |
| Nombre de nodo | Geist sans | 12px, 600 | Etiquetas legibles |
| Subetiqueta | Geist Mono | 9px | Puertos, URL, tipos de campo |
| Eyebrow y tag | Geist Mono | 7 a 8px, mayusculas, tracking | Tags de tipo, ejes |
| Etiqueta de flecha | Geist Mono | 8px | Anotacion sobre flechas |
| Callout editorial | Instrument Serif italica | 14px | Solo comentarios laterales |

Fuente unica para los tres alfabetos latinos mas Hangul, Han tradicional y cirilico:

```html
<link href="https://fonts.googleapis.com/css2?family=Instrument+Serif:ital@0;1&family=Geist:wght@400;500;600&family=Geist+Mono:wght@400;500;600&family=Noto+Serif:ital@0;1&family=Noto+Sans+KR:wght@400;500;600&family=Noto+Serif+KR:wght@400&family=Noto+Sans+TC:wght@400;500;600&family=Noto+Serif+TC:wght@400&display=swap" rel="stylesheet">
```

Reglas duras de tipo:

- Mono solo para contenido tecnico. Nunca JetBrains Mono como fuente general.
- Coreano y chino tradicional extienden la familia sin cambiar el skin: `'Geist', 'Noto Sans KR', sans-serif` o `'Geist', 'Noto Sans TC', sans-serif`. Titulos con `'Instrument Serif', 'Noto Serif KR', serif`.
- Coreano y Han no van en slots de 7 a 8px mono en mayusculas. En eyebrow, etiqueta de flecha o leyenda pasan a sans 12px peso 500 sin tracking ni mayusculas, con mascara de 16px de alto.
- Cirilico mantiene el tratamiento latino porque Geist cubre cirilico. Titulos con `'Instrument Serif', 'Noto Serif', serif`, con Noto Serif antes que las serif CJK.
- Subetiquetas tecnicas quedan en latin. Piso de 12px para Hangul y Han: si no cabe, corte el nombre, no reduzca el tipo.


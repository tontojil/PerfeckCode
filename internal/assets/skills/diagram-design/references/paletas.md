# Paletas (presets)

Un diagrama hereda un solo skin: cambie los valores de rol, no los hex en la logica. El skin por defecto vive en la seccion 4 de `SKILL.md`; esta referencia agrega tres presets completos alternativos. Elija preset antes de elegir el tipo visual (seccion 2 de `SKILL.md`).

Regla de eleccion, una linea por preset:

- `blueprint` — Specs, deployment y current-state de IT: papel frio, tinta navy, un solo azul de linework.
- `graphite` — Slides y docs oscuros: papel bone en claro, carbon tibio en oscuro, un solo acento cobre.
- `mono-print` — Impresion, PDF y revistas: tinta negra y gris, sin rellenos a color; el acento es peso de tinta, no segundo tono, y sobrevive escala de grises.

Adaptado de `cathrynlavery/diagram-design` v2.6 (MIT), `skills/diagram-design/references/presets/`. Valores hex exactos del origen; no invente colores.

## blueprint

| Rol | Proposito | Claro | Oscuro |
|---|---|---|---|
| `paper` | Fondo de pagina, relleno por defecto | `#f4f7fb` | `#1b2436` |
| `paper-2` | Contenedor, relleno secundario | `#e8eef5` | `#243044` |
| `ink` | Texto primario, trazo primario | `#1a2744` | `#f4f7fb` |
| `ink-strong` | Texto sobre rellenos accent al 85% | `#ffffff` | `#111111` |
| `muted` | Texto secundario, flecha por defecto | `#3d4f72` | `#b7c3d4` |
| `soft` | Subetiquetas, limites | `#4a6285` | `#8fa0b8` |
| `rule` | Bordes hairline | `rgba(26,39,68,0.12)` | `rgba(244,247,251,0.12)` |
| `rule-solid` | Bordes fuertes, baselines | `#b7c3d4` | `rgba(183,195,212,0.25)` |
| `accent` | Foco, maximo 1 a 2 por diagrama | `#1b4f9c` | `#7eb3f0` |
| `accent-tint` | Relleno de cajas con borde accent | `rgba(27,79,156,0.08)` | `rgba(126,179,240,0.10)` |
| `link` | Llamadas HTTP o API, flechas externas | `#1b4f9c` | `#7eb3f0` |

`accent` y `link` comparten `#1b4f9c`: linework y foco son el mismo color. Un solo tono. Titulos y callouts van en Geist sans (no Instrument Serif) en este preset.

## graphite

| Rol | Proposito | Claro | Oscuro |
|---|---|---|---|
| `paper` | Fondo de pagina, relleno por defecto | `#f3f1ec` | `#1c1b19` |
| `paper-2` | Contenedor, relleno secundario | `#e8e4db` | `#2a2824` |
| `ink` | Texto primario, trazo primario | `#1c1b19` | `#f3f1ec` |
| `ink-strong` | Texto sobre rellenos accent calidos | `#111111` | `#111111` |
| `muted` | Texto secundario, flecha por defecto | `#4f4b44` | `#c8c3b8` |
| `soft` | Subetiquetas, limites | `#6b665c` | `#a39e92` |
| `rule` | Bordes hairline | `rgba(28,27,25,0.12)` | `rgba(243,241,236,0.12)` |
| `rule-solid` | Bordes fuertes, baselines | `#c4bfb4` | `rgba(196,191,180,0.25)` |
| `accent` | Foco, maximo 1 a 2 por diagrama | `#a2572c` | `#e89a5c` |
| `accent-tint` | Relleno de cajas con borde accent | `rgba(162,87,44,0.08)` | `rgba(232,154,92,0.10)` |
| `link` | Llamadas HTTP o API, flechas externas | `#8a4a24` | `#e8a070` |

`link` queda en la familia cobre (`#8a4a24` / `#e8a070`), nunca un segundo tono. Titulo y callout en Instrument Serif italica.

## mono-print

| Rol | Proposito | Claro | Oscuro |
|---|---|---|---|
| `paper` | Fondo de pagina, relleno por defecto | `#f7f7f4` | `#1c1c1c` |
| `paper-2` | Contenedor, relleno secundario | `#ecece8` | `#262626` |
| `ink` | Texto primario, trazo primario | `#2b2b2b` | `#f2f2f0` |
| `ink-strong` | Texto sobre rellenos accent | `#ffffff` | `#111111` |
| `muted` | Texto secundario, flecha por defecto | `#4a4a4a` | `#c8c8c8` |
| `soft` | Subetiquetas, limites | `#5c5c5c` | `#9a9a9a` |
| `rule` | Bordes hairline | `rgba(26,26,26,0.12)` | `rgba(242,242,240,0.12)` |
| `rule-solid` | Bordes fuertes, baselines | `#b0b0b0` | `rgba(176,176,176,0.25)` |
| `accent` | Foco, maximo 1 a 2 por diagrama | `#111111` | `#f0f0f0` |
| `accent-tint` | Relleno de cajas con borde accent | `rgba(17,17,17,0.08)` | `rgba(240,240,240,0.10)` |
| `link` | Llamadas HTTP o API, flechas externas | `#111111` | `#f0f0f0` |

Sin acento cromatico: el foco es tinta mas pesada que sigue leyendose en gris o impresion monocroma. Titulo y callout en Instrument Serif italica.

## Paleta de series (solo tipos de multi-serie)

Opt-in para tipos donde hay que distinguir entidades superpuestas (hoy: radar). `accent` queda reservado a la serie focal; esto cubre el resto. Rellenos al 0.18 de opacidad en claro y 0.22 en oscuro, trazos a color entero. Nunca la lleve a tipos que no son de chart: arquitectura y swimlane siguen con variantes muted-ink.

| Token | Target | Claro | Oscuro |
|---|---|---|---|
| `series-1` | blueprint | `#6b7f93` | `#8fa3b8` |
| `series-2` | blueprint | `#5a7390` | `#7e97b0` |
| `series-3` | blueprint | `#7a8aa0` | `#9aabc0` |
| `series-4` | blueprint | `#4e6780` | `#7290a8` |
| `series-5` | blueprint | `#77849a` | `#a8b4c2` |
| `series-1` | graphite | `#6b6458` | `#a39a8c` |
| `series-2` | graphite | `#5c564c` | `#b8b0a2` |
| `series-3` | graphite | `#7a7266` | `#8e867a` |
| `series-4` | graphite | `#4f4a42` | `#c4bcb0` |
| `series-5` | graphite | `#8a8378` | `#7a7368` |
| `series-1` | mono-print | `#5a5a5a` | `#b0b0b0` |
| `series-2` | mono-print | `#6e6e6e` | `#9a9a9a` |
| `series-3` | mono-print | `#4a4a4a` | `#c4c4c4` |
| `series-4` | mono-print | `#7a7a7a` | `#8e8e8e` |
| `series-5` | mono-print | `#3d3d3d` | `#d0d0d0` |

## Contraste WCAG (contrato)

Todo texto regular, incluido `soft`, `link` y `accent` usados como texto: **minimo 4.5:1** contra la superficie real donde se apoya. Resto del contrato:

| Uso | Minimo contra su fondo real |
|---|---|
| Texto regular, incluido `soft`, `link` o `accent` como texto | 4.5:1 |
| Texto grande (24px+, o 18.7px+ en peso 600+) | 3:1 |
| Marcas no textuales esenciales: lineas, flechas, bordes, focus, puntos de datos | 3:1 contra el color adyacente |
| Reglas decorativas y tintes translucidos (`rule`, `paper-2`, `accent-tint`, opacidades) | Sin minimo, pero nunca el unico portador de significado |

Tres reglas de aplicacion: (1) un rol usado en varios papeles pasa por el umbral mas duro — `accent` como etiqueta se mide a 4.5:1, no a 3:1; (2) un translucido se compone primero sobre `paper` y recien ahi se mide — un valor a opacidad 0.5 puede fallar aunque pase a plena fuerza; (3) medir contra la superficie donde el texto cae, no contra `paper` — dentro de `accent-tint` u sobre `paper-2` el ratio baja.

Valores verificados del origen (texto regular contra `paper` de cada skin):

- blueprint: claro `accent` 7.39:1, `soft` 5.79:1, `link` 7.39:1, `muted` 7.63:1 sobre `#f4f7fb`; oscuro `accent` 7.09:1, `soft` 5.83:1, `link` 7.09:1 sobre `#1b2436`.
- graphite: claro `accent` 4.73:1, `soft` 5.06:1, `link` 6.03:1, `muted` 7.68:1 sobre `#f3f1ec`; oscuro `accent` 7.55:1, `soft` 6.44:1, `link` 7.94:1 sobre `#1c1b19`.
- mono-print: claro `accent` 17.59:1, `soft` 6.23:1, `link` 17.59:1, `muted` 8.26:1 sobre `#f7f7f4`; oscuro `accent` 14.95:1, `soft` 6.06:1, `link` 14.95:1 sobre `#1c1c1c`.

## Reglas duras al aplicar un preset

- Un solo `accent`. Dos acentos borra la senal de foco.
- Si la marca trae 8 colores, elija 3 (`paper`, `ink`, `accent`); el resto son variantes `muted`.
- No altere el tratamiento por tipo de nodo: el de la seccion 4 de `SKILL.md` aplica en los tres presets.
- El fondo sigue siendo un blanco neutro (frio, tibio o de impresion), nunca blanco puro `#ffffff`.
- Los tres presets son skin de paleta: no agregan fuentes, scripts ni referencias externas.

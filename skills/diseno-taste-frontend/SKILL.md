---
name: diseno-taste-frontend
description: "Sitios empresa con direccion de arte verificada en navegador real: una idea por pantalla, foto real y gate de cierre. Usela para construir, redisenar o revisar landing, empresa, tienda, cafe, hotel, SaaS o juego cuando el resultado se ve generico o hecho por IA. (taste-skill, anti-slop, landing, verificacion visual)"
---

# Diseno Taste Frontend

Adaptacion en espanol neutro de `design-taste-frontend` (taste-skill v2.5.1, MIT, Leonxlnx).
Fuente: https://github.com/leonxlnx/taste-skill
Instalacion upstream opcional: `npx skills add https://github.com/leonxlnx/taste-skill --skill design-taste-frontend`
Sincronizada el 2026-11-30. En caso de conflicto con el brief del cliente, manda el brief.

## Cuando usar

- Construye o redisena un sitio empresa completo (landing, empresa, producto, tienda, cafe, hotel, estudio, SaaS, herramienta IA, juego) y el resultado actual se ve generico o hecho por IA.
- Necesita direccion de arte con decision (no solo tokens): que paleta va con este rubro, que hero, que foto, que momento.
- Quiere verificacion en navegador real antes de entregar (checker mas gate de cierre), no solo revision visual.
- NO la use si ya hay un DESIGN.md o sistema Stitch definido: vaya a `buen-gusto-diseno`.
- NO la use para un componente aislado o un ajuste puntual de UI: vaya a `diseno-frontend`.
- NO la use para disenar el spec sin implementar: eso lo hace `disenador-ui-ux`. Usted implementa con `desarrollador-frontend`.

## Relacion con las otras skills de diseno

| Situacion | Skill |
|---|---|
| Sitio completo que se ve generico, necesita direccion de arte y verificacion en navegador | `diseno-taste-frontend` (esta) |
| Componente o pantalla aislada, direccion estetica anti-generica sin kit pesado | `diseno-frontend` |
| Generar DESIGN.md para Stitch como fuente unica de verdad | `buen-gusto-diseno` |
| Refinar prompt vago antes de generar en Stitch | `mejorar-prompt` |
| Auditar diseno existente desde su codigo | `stitch-extraer-diseno` |

## Requisitos

- Node.js 22 o superior y Chrome, Edge o Chromium instalado (`CHROME_PATH` si esta en ruta no estandar). Opcional: `ffmpeg` para salida WebP y recorte movil de foto hero.
- No necesita API keys. Las fotos de ejemplo de Wikimedia Commons funcionan sin red; fotos adicionales, Google Fonts o iconos de marca usan red.
- Si instalo el upstream completo, el kit vive en su carpeta de skill y se copia a `assets/` del proyecto. Esta adaptacion funciona sin el kit: aplica las reglas y el flujo con sus propias herramientas.

## Reglas de la casa (mandan sobre todo lo demas)

1. Sin pie ni descripcion bajo ninguna imagen, render o visual. Los creditos van en una sola linea del footer.
2. Cada visual dibuja en 1440, 1024, 768 y 390. Nada de bloques vacios.
3. Una seccion por pantalla: el hero solo en la primera, cada seccion mide 1 o 2 pantallas a 1440x900. Excepcion: seccion `photo-chapters` viva, 3 o 4 pantallas.
4. Bordes izquierdo y derecho iguales en todo el contenido.
5. Micro-animacion hover en todo lo clicable: tarjeta levanta 2px, foto hace zoom 1.02 a 1.03 dentro de su marco, botones responden al hover y al click, subrayados se dibujan, loops de tarjeta ciclan en 2.5 a 4 s. Sin tilt, sin carruseles, sin tabs temporizados. Cada hero entra una vez al cargar (`data-enter`) y cada pagina lleva uno o dos momentos repartidos.
6. Fotos reales donde calcen, mejores fondos, mejores heroes y mejores fuentes. Iconos reales a todo color (el icono real del producto conocido) y diagramas pequenos con pulsos en las tarjetas.
7. Efectos shader y escenas solo en paginas tecnicas (software, IA, devtools, gaming, fintech, hardware). Un cafe, hotel, tienda, estudio o servicio lleva fotos, tipografia y color plano, mas su entrada de hero y su momento foto o tipo en su propia seccion. Cero WebGL ahi.
8. Direcciones: solo calle y barrio (sin calle dada: solo el barrio). Sin numero interior, sin codigo postal ni coordenadas, sin RUT ni VAT, sin telefono en formato real. Contactos sobre dominio `.example`.
9. Nada inventado: sin reviews, clientes, cifras, metricas ni uptime inventados. Sin dato real disponible, use etiqueta clara tipo `[dato pendiente]`, nunca `99.99%` ni `124ms`.

## El rubro decide todo

Escriba el rubro en la primera linea del plan y declarelo en la pagina (`<html data-type>`, `<meta name="page-type">` y `<meta name="site-kind">` con el mismo valor).

| Brief | page type | site-kind | kind |
|---|---|---|---|
| App, SaaS, IA, devtool, fintech o banca, estudio que vende su software | software | software | software |
| Juego o estudio que lanza su juego | software | gaming | gaming |
| Hardware o dispositivo (dron, teclado, robot) | product | tech | tech |
| Otro producto fisico o marca (silla, bici, cafe en grano) | product | other | product |
| Se contrata gente: clinica, abogado, agencia, estudio, oficio | service | other | service |
| Se visita el lugar: cafe, bar, restorant, hotel, tienda, taller | place | other | place |

Un taller que tambien abre puerta o ensena (ceramica con tienda) es `place`. Solo es `product` si nada pasa en la puerta.

"Tech" abajo significa site-kind software, gaming o tech. "Other" es todo lo demas. Efectos, loops, fondos CSS decorativos, dark pages y heroes oscuros son solo tech. Other lleva fotos, color plano, iconos reales, entrada de hero y momento foto o tipo.

## Plan de pagina por rubro (resumen)

- Place (cafe, hotel, tienda, lugar): mandan las fotos, 12 a 20 en pagina completa y 8 a 12 en compacta. El hero es foto cuando el rubro la admite. La visita va en la segunda pantalla, despues la oferta y el lugar. Sin efectos ni diagramas. Paleta segun rubro, fotos cuadradas, un solo estilo de boton.
- Producto y servicio (site-kind other): mandan el producto, la gente, las salas y el trabajo, dos o mas fotos por pantalla en producto. Iconos reales de las herramientas que el estudio usa. Como maximo un diagrama quieto. Fondos planos y una franja de marca. Sin shader, sin escena, sin loop. Un producto fisico sin fotos se muestra con fotos del mismo tipo de objeto marcadas como suplentes en el reporte, nunca con dibujos ni stock de utileria.
- Tech (software, gaming, hardware): manda el producto del cliente a tamano real. Software: su propia UI como HTML vivo mostrando lo que hace (un code review muestra un diff rojo y verde con su accion Aceptar), nunca un dashboard generico ni solo fragmentos. Hardware: sus fotos o suplentes del mismo tipo, render solo si el brief pide 3D. Juego: su nombre en el h1, linea de lanzamiento y su mundo como key art a sangre. De 60 a 80 palabras por pantalla fuera de mocks UI. Un efecto, uno o dos momentos en sus propias secciones, maximo cuatro contextos WebGL vivos.
- Ningun objeto carga la pagina solo: el hero mas dos secciones como maximo muestran el mismo objeto. El resto lo cargan otros visuales del brief.

## Ejecucion

0. Stack. Carpeta vacia: pagina estatica desde `assets/starter.html` del kit upstream. Proyecto existente (React, Next.js, Vue, Svelte, Astro, Tailwind): construya en su stack, con el kit copiado a su carpeta publica y cargado como archivos planos. Next.js: export estatico y verificacion sobre lo construido.

1. Lea el brief. Anote rubro, que se vende, quien compra, la accion principal (reservar, comprar, probar gratis, como llegar) y el material real (logo, fotos, precios, direccion, horario). Arme el gate antes de que exista pagina.

```bash
node <skill>/scripts/gate.mjs --start index.html --kind <kind> --category "<que se vende>" --primary "<accion principal>"
```

En framework, reemplace `index.html` por la URL del dev server o la pagina construida y reconstruya antes de cada corrida del gate.

2. Escriba todo el copy primero. El h1 nombra la categoria y al comprador o el lugar (un juego: su nombre y genero), la primera pantalla trae un dato duro, cada titular lleva sustantivo, cada boton es verbo mas objeto. Nada se inventa salvo marca acunada (buscada primero) y en lugares horarios y precios plausibles marcados con `data-assumed`.

3. Planifique por pantallas. Linea 1: el rubro. Linea 2: el reparto (paleta segun rubro y por que calza, pairing tipografico, hero, fondos, efecto, momentos, escena). Despues una linea por seccion: id, su idea, su imagen, su tipo, sus pantallas (1 o 2), que seccion lleva momento y por que se mueve. Elija las fotos ahora.

4. Reparta, no elija por gusto. Con el kit upstream, cada comando guarda historial para que las paginas difieran:

```bash
node <skill>/assets/layout/deal.mjs --type <page type> --has <photo,ui,film,object,setting> --history .taste-skill/layout-history.json
node <skill>/scripts/start.mjs deal --page <kind> --trade <rubro> --history .taste-skill/history.json
node <skill>/scripts/start.mjs css --page <kind> --palette <id> --type <id> --radius soft --history .taste-skill/history.json
node <skill>/scripts/moments.mjs pick --page <kind> --count 1|2 --fits section,statement --photo --history .taste-skill/history.json
```

Sin kit instalado, replique el reparto a mano: una paleta hecha para el rubro (nunca violeta), un pairing de Google Fonts para el tipo de pagina, un hero de la lista (split, centred, product, photo, place, collage, editorial, word, film, statement, triptych), uno o dos momentos foto o tipo. Anote el reparto en la linea 2 del plan y en el comentario al inicio del `<body>`, y construya exactamente eso.

5. Construya. Hero primero, una sola accion principal, maximo dos acciones en hero. Una escala de titulares, un par boton primario y secundario, un estilo de tarjeta, un radio, un estilo de link. Formularios con etiqueta visible, error bajo su campo, confirmacion solo tras envio real. Cada link llega, cada form envia. Iconos reales como archivos locales, nunca dibujados.

6. Verifique en navegador real sobre http (nunca `file://`), con Chrome headless, de a un script por vez:

```bash
node <skill>/scripts/copy-lint.mjs index.html --kind <kind>
node <skill>/scripts/consistency.mjs index.html --widths 1440,1024,768,390 --profile <dir> --page <kind> --category "<que se vende>" --primary "<accion principal>"
node <skill>/scripts/shoot.mjs --url index.html --w 1440 --out shots/1440.png --profile <dir>
node <skill>/scripts/perf.mjs index.html --profile <dir>
node <skill>/scripts/gate.mjs index.html
```

Sin kit, aplique el equivalente: linter de copy propio, revision a 1440, 1024, 768 y 390 mas 320 por overflow y tap-size, screenshots por seccion, peso de imagenes y reporte. Corrija cada FAIL y repita hasta `GATE: PASS` o `GATE: OPEN`, maximo tres rondas. Un FAIL que juzgue falso se dispensa en `.taste-skill/waivers.json` con su motivo, nunca tocando el checker. Reporte final: linea `GATE:` primero, despues dispensas, FAIL abiertos, rubro y reparto, copy dudoso, fotos suplentes y slots del cliente pendientes.

## Checklist de entrega

- [ ] Primera pantalla dice que se vende, para quien o donde, con un dato duro. El hero la llena sola y su boton principal esta dentro.
- [ ] Una seccion por pantalla, h2 primero y alineado arriba, sin titulares ni fotos vecinas coladas, sin secciones ralas.
- [ ] Bordes iguales, sin scroll lateral, nada fuera de grilla a 320.
- [ ] Cada visual dibuja en todos los anchos. Sin caption bajo imagen. Creditos en una linea del footer. Sin placeholders ni direcciones `.example` impresas.
- [ ] Lo correcto para el rubro: fuera de tech sin efectos ni escenas. El producto se muestra grande y entero, una foto distinta por seccion, cada promesa del titular con su foto.
- [ ] Motion responde al puntero en todo lo clicable, sin tilt ni carruseles. Hero entra una vez. Uno o dos momentos. Loops 2.5 a 4 s. Con motion reducido todo descansa y nada queda oculto.
- [ ] Contactos segun regla 8. Teclado completo: skip link primero, anillo visible, sin trampas, menu con estado, lang y metas.
- [ ] Un sistema: un par de botones, una tarjeta, un radio, una escala de titulares, contraste 4.5:1 en texto y 3:1 en grande e interfaz.
- [ ] Copy con verbos, maximo dos acciones en hero, sin palabras slop ni frases stock, sin datos inventados.
- [ ] Rapida: sin filas FAIL en peso, contextos ni layout shift.
- [ ] Movil: una columna a 390, botones full width, targets de 44px, menu pantalla completa, sin choques bajo barra fija.
- [ ] A ojos: al lado de referencias buenas se lee como sitio empresa profesional. Nada torcido, cortado ni superpuesto.

## Nunca

- Fade-in por scroll en cada seccion, parallax en texto, scroll-jacking ni parpadeos.
- Fotos stock pasadas por producto, gente o lugar del cliente. Pagina de producto que nunca muestra el producto.
- Imitacion dibujada de un logo real. Reviews, clientes o cifras inventadas.
- Violeta o lavanda en el diseno propio: acento, fondo, degradado, efecto o tinta.
- Copiar codigo, copy, fotos o efecto insignia de un sitio de referencia.
- Editar los archivos del kit para pasar un check: se reporta y se verifica de nuevo tras el cambio.

## Referencias

- Repo y docs: https://github.com/leonxlnx/taste-skill y https://tasteskill.dev
- Diseno base de esta casa: skill `diseno-frontend` (principios Anthropics) y `buen-gusto-diseno` (DESIGN.md para Stitch).
- Accesibilidad: skill `accesibilidad-wcag`. Motion React: skills GSAP y `gsap-react`.
- Licencia upstream: MIT (Leonxlnx). Esta adaptacion mantiene autoria y no copia fotos ni codigo del kit.

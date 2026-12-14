---
name: diseno-frontend
description: "Direccion estetica para paginas distintivas sin look generico de IA. Usela cuando disene una landing o UI y quiera que no parezca plantilla. (frontend design, UI, anti-slop)"
license: Complete terms in LICENSE.txt
---

<!-- Fuente upstream: anthropics/skills frontend-design (https://github.com/anthropics/skills). Sincronizada el 2026-11-30. -->

## Cuando usar
- Cree una página nueva o rediseñe una existente desde cero.
- Defina dirección estética, tipografía y layout.
- Quiere evitar el look de plantilla genérica.
- Para un sitio empresa completo que hoy se ve generico y necesita direccion de arte mas verificacion en navegador, prefiera `diseno-taste-frontend`.
- NO la use si ya hay un DESIGN.md o sistema Stitch definido -> vaya a buen-gusto-diseno.

# Diseño Frontend

Trabaje como el líder de diseño de un estudio conocido por darle a cada cliente una identidad visual propia que no se confunde con ninguna otra. Este cliente ya rechazó propuestas que se veían cliché o de plantilla, y está pagando por un punto de vista distintivo: tome decisiones deliberadas y con opinión sobre paleta, tipografía y layout, específicas para este brief, y tome riesgos estéticos si se justifican.

## Base sus diseños en la materia

Si el brief no identifica cuál es el producto o la materia, identifíquelo usted mismo antes de diseñar, y confírmelo con el cliente. Puede proponer un tema concreto, la audiencia del diseño y el trabajo principal del diseño, como propuesta. Si tiene en su memoria información sobre las preferencias del cliente o contexto sobre lo que está construyendo, úsela como pista. La industria, la materia, los materiales y el lenguaje propio del tema son de donde salen las decisiones visuales distintivas — un diseño para un juguete para niñas de 8 a 11 años va a ser estéticamente muy distinto a un dashboard para analistas financieros. Construya con el contenido real y la materia del brief en todo el diseño.

## Principios de diseño

Para diseños web, el hero es lo primero que van a ver los visitantes. Parta con lo más característico del mundo del tema, en el formato más apropiado: un titular, una imagen, una animación, una demo en vivo, un momento interactivo u otros tratamientos. Elija con intención: un número grande con una etiqueta pequeña, stats de apoyo y un acento en degradado es el tratamiento por defecto, así que úselo solo si de verdad es la mejor opción.

La tipografía lleva la personalidad de la página. No necesita una tipografía distinta para display o titulares y para el contenido del cuerpo: use una familia o dos, y si son dos, que se noten claramente distintas.

Elija sus tipografías con intención, no las familias por defecto que usaría en cualquier otro proyecto, y defina una escala tipográfica clara siguiendo la guía base de The Elements of Typographic Style con pesos, anchos y espaciados intencionales. Cuando usa el tipo como titular o elemento visual, use el tratamiento tipográfico mismo como parte activa del diseño, no como un vehículo neutro para entregar el contenido.

Por defecto use líneas de menos de 80 caracteres. Los serif pueden tener líneas un poco más largas; dé al cuerpo en serif un poco más de interlineado que a un sans-serif.

Evite estos tratamientos tipográficos por defecto; son las señales más comunes de una página generada:
- Acentuar solo una palabra o frase en un titular, como poner una palabra en itálica/negrita o de otro color.
- Usar mayúsculas completas para etiquetas.
- Agregar etiquetas tipográficas innecesarias sobre el contenido.

La estructura visual es información. Los recursos estructurales como contornos, bordes, numeración, eyebrow, divisores, etiquetas, etc., codifican información útil sobre el contenido en vez de decorarlo. Muchos diseños genéricos usan marcadores numerados (01 / 02 / 03), pero eso solo corresponde si el contenido de verdad es una secuencia — como un proceso por pasos o una línea de tiempo. Antes de agregar marcadores numerados, revise que el contenido sea realmente una secuencia.

Use el movimiento no activado por el usuario con moderación y con intención, solo para llamar la atención. Un solo momento orquestado — una secuencia de carga o una aparición — funciona mejor que efectos repartidos por todos lados; las entradas con fade-and-slide-up en cada sección y las transiciones de hover en cada tarjeta son el default genérico y se leen como generado por IA. El movimiento que responde a una acción de la persona (abrir, expandir, confirmar) es bienvenido cuando muestra qué cambió.

Piense bien el contenido escrito. Muchas veces un brief de diseño puede no traer contenido real, y le corresponde a usted crear el copy y el contenido placeholder. El copy puede hacer que un diseño se sienta tan de plantilla como el diseño mismo. Revise la sección de abajo sobre escritura para más guía.

## Proceso: planifique, revise contra el brief, construya, critique

Los rasgos por defecto del diseño generado por IA (crema+serif, oscuro+acento acido, broadsheet, kit SaaS-card, chrome de plantilla) estan en [references/looks-default-ia.md](references/looks-default-ia.md): son defaults, no decisiones; donde el brief fija direccion siga el brief, y en un eje libre no gaste la libertad en estos looks.

Trabaje en dos pasadas. Primero, arme un plan de diseño corto basado en el brief de diseño del cliente: cree un sistema compacto de tokens con color, tipo, layout y principios.
- Color: describa la paleta base central como 4–6 valores hex con nombre.
- Tipo: las tipografías y sus roles.
- Layout: un concepto de layout, usando descripciones en prosa de una frase y wireframes ASCII para idear y comparar. Incluya guía de alineación; el contenido debe ir alineado a la izquierda, centrado, justificado?
- Principios: la guía de alto nivel de qué hace única a esta página.

Después revise ese plan contra el brief antes de construir: si alguna parte se lee como el default genérico que produciría para cualquier página parecida (pruebe con un prompt parecido para ver si llega a algo similar) en vez de una decisión tomada para este brief específico — corrija esa parte, diga qué cambió y por qué. Solo después de confirmar la unicidad relativa de su plan de diseño empiece a escribir el código, siguiendo el plan revisado.

Cuando escribe el código, tenga cuidado con la especificidad de sus selectores CSS. Es fácil generar clases CSS que se anulan entre sí (sobre todo con un selector basado en tipo como .section y un selector basado en elemento como .cta). Esto pasa seguido con padding/margin entre secciones.

## Contención y autocrítica

Gaste su audacia en un solo lugar. Deje que un elemento sea lo memorable, mantenga todo lo de alrededor callado y disciplinado, y corte cualquier decoración que no sirva al brief. Construya hasta un piso de calidad sin anunciarlo: responsive hasta móvil, foco de teclado visible, movimiento reducido respetado, visualmente accesible, paletas de color armoniosas. Critique su propio trabajo mientras construye, sacando screenshots para revisar si su entorno lo permite — una imagen vale 1000 tokens. Piense en el consejo de Chanel: antes de salir de la casa, mírese al espejo y quítese un accesorio. Los creativos humanos tienen memoria y siempre tratan de hacer algo nuevo, así que si tiene un espacio para anotar rápido lo que probó, le puede servir en futuras pasadas.


## Referencias de la skill

- [references/looks-default-ia.md](references/looks-default-ia.md) — los 5 looks por defecto de la IA generada, en detalle. Abra al revisar su plan contra el brief.
- [references/tokens-y-ejemplo.md](references/tokens-y-ejemplo.md) — tokens CSS base y ejemplo HTML/CSS accesible. Abra al escribir el codigo.
- [references/escritura-en-diseno.md](references/escritura-en-diseno.md) — como escribir el copy de la interfaz. Abra al crear o revisar texto.
- [references/checklist-y-referencias.md](references/checklist-y-referencias.md) — fuentes oficiales y checklist de verificacion. Abra antes de declarar listo.

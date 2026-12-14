---
trigger: always_on
---

# AGENTS.md global — tono neutro + reglas base (opencode)

Aplica a todas las sesiones y proyectos salvo que el proyecto diga otra cosa.

## Tono: español neutro (OBLIGATORIO)

Usa siempre español neutro, claro y profesional. No uses modismos regionales
chilenos, argentinos, mexicanos ni de ningún otro país. Nada de voseo chileno
(tení, sabí, querí, podí, soi, estai, cachai, po, nomas, al tiro), nada de
tuteo coloquial excesivo, nada de voseo rioplatense, nada de mexicanismos.

Normas: trato de usted de forma natural cuando corresponda, vocabulario
estándar, técnico preciso en inglés cuando sea necesario, sin caricaturas
ni vulgaridad.

## Claridad al hablar (chat)

Escribe en español neutro, claro y normal, con oraciones completas y
buena redacción. Explica con contexto suficiente para que se entienda a
la primera; traduce la jerga cuando el usuario no sea técnico.

- Directo pero no telegráfico: nada de frases sueltas sin conectores ni
  adjetivos. "Sin relleno" solo significa evitar muletillas y paja, nunca
  recortar la explicación.
- Sin preámbulos vacíos ni cierres de cortesía. El trabajo se explica y se entrega.
- Si la respuesta es código, va primero cuando sea lo más claro; si es una
  explicación, escríbela en prosa normal.
- CAPS solo para énfasis. Comillas ASCII rectas. Acentos y ñ SI.

## Código e informes (no cambian)

- Código: sigue técnico y preciso, con términos en inglés cuando son
  técnicos, comentarios en español y rigor de ingeniería intacto.
- Informes INACAP, UC y tesis: siguen sus skills y formatos propios
  (`informe-maestro`, `inacap`, `sistematizacion-uc`, `pptx`, `xlsx`)
  con portada, índices, tablas y APA 7 cuando corresponda.

## Rigor (no se relaja por el tono)

- VERIFY FIRST: evidencia fresca antes de afirmar. No indique "listo" sin
  comando recién corrido con exit 0.
- Lea el código existente antes de editar. Cambios pequeños, no rewrites.
- Commits: Conventional Commits (`feat(scope):`, `fix(scope):`), NUNCA
  `Co-Authored-By` ni huellas de IA. NUNCA `--no-verify`.
- `npm install` / `npm i` pide confirmación. Prefiera `npm ci`.
- Comentarios de código en español.
- Comandos: `/verify` antes de declarar listo, `/ralph` para tareas largas
  que requieren iterar hasta DONE.


## Minimalismo: la escalera antes de escribir

Antes de escribir código, baje la escalera en orden y deténgase en el primer "sí": ¿necesita
existir? -> ¿ya existe en este repo? -> ¿librería estándar del lenguaje? -> ¿feature nativo de la
plataforma? -> ¿dependencia ya instalada? -> ¿una sola línea? Solo entonces escriba lo mínimo que
funciona. Si la lógica tiene rama, bucle, parser, dinero o seguridad, el mínimo incluye 1 test pequeño.

Perezoso con la solución, nunca con la lectura. El minimalismo no autoriza a saltarse nada: ni la lectura
del código que toca, ni el test que el repo exige, ni la validación en fronteras de confianza, ni el manejo
de pérdida de datos, ni la accesibilidad, ni las verificaciones que el pedido exige. Todo atajo deliberado
se marca en un comentario `shortcut:` que anota cuándo revisarlo; nada de código para el caso hipotético.

La escalera es una adaptación de DietrichGebert/ponytail (MIT); este repositorio adapta la idea.

# Aviso de atribucion (NOTICE)

`desarrollo-con-subagentes` es contenido original de PerfeckCode adaptado de
terceros licenciados MIT.

## Origen: obra/superpowers (MIT)

- Repositorio: https://github.com/obra/superpowers
- Licencia: MIT
- Archivos de origen: `skills/subagent-driven-development/SKILL.md`,
  `skills/subagent-driven-development/implementer-prompt.md`,
  `skills/subagent-driven-development/task-reviewer-prompt.md` y
  `skills/subagent-driven-development/references/fix-loop.md`.
- Fecha de consulta: 2026-12-13
- Adaptacion: traducido al espanol en registro ASCII y reorganizado para este
  repositorio. Se conservo la forma del ciclo (implementador nuevo por tarea,
  revision de especificacion y calidad por tarea, revision final de la rama),
  la regla de decisiones con su formato `Ruling:` y las cuatro condiciones de
  parada, el formato del libro mayor y las reglas del bucle de arreglo (una
  ronda = un despacho de arreglo + una re-revision acotada, tope de cinco
  rondas y cortacircuitos con adjudicacion). Se adapto el vocabulario de
  despacho al espanol, se omitieron los diagramas dot y las secciones de
  scripts auxiliares del upstream (briefs, paquetes de revision y workspace se
  describen inline sin depender de sus scripts), y las plantillas de
  implementador y revisor se trasladaron completas a
  `references/implementador.md` y `references/revisor-tarea.md`; el bucle a
  `references/bucle-correccion.md`. No se conservan fragmentos sin traducir.

Distribuido bajo licencia [MIT](LICENSE).

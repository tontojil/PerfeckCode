---
name: desarrollo-con-subagentes
description: "Ejecutar un plan de implementacion por tareas con subagentes: un implementador nuevo por tarea, revision de especificacion y de calidad despues de cada una, revision final de toda la rama y decisiones anotadas en un libro mayor. Use al ejecutar planes con tareas mayormente independientes o al coordinar varios agentes. (subagentes, orquestacion, plan por tareas, revision por tarea)"
---

# Desarrollo con subagentes

Ejecute el plan despachando un implementador nuevo por tarea, una revision por
tarea (especificacion + calidad) despues de cada una, y una revision final de la rama.

**Por que subagentes:** delega cada tarea en un agente con contexto aislado. Usted
construye exactamente lo que el agente necesita (nunca hereda el historial de su
sesion) y preserva su propio contexto para el trabajo de coordinacion.

**Principio central:** implementador nuevo por tarea + revision (especificacion y
calidad) por tarea + revision final amplia = alta calidad con iteracion rapida.

## Antes de empezar

- Aisle el trabajo: use un worktree propio o verifique el existente. Nunca
  implemente en `main`/`master` sin consentimiento explicito del humano.
- Lea el plan una vez y note su contexto y restricciones globales. Si el plan
  nombra una especificacion, lea esa tambien: la especificacion es la autoridad
  que obliga y el plan es su argumento; los conflictos internos del plan se
  resuelven contra la especificacion.
- El progreso vive en un archivo, no en su memoria: la compactacion la destruye,
  y controladores sin libro mayor han re-despachado secuencias completas de
  tareas ya terminadas.

## Decisiones, no bloqueos

Un plan en marcha no espera a un humano ante cada ambiguedad. Conflictos,
ambiguedades, defectos del plan, un tope que habria pedido exceder: decida
usted. La especificacion obliga, el plan argumenta y su criterio resuelve lo que
ninguno de los dos responde. Anote cada decision en el libro mayor con el
formato exacto:

```
Ruling: <que decidio> — por que — que costo tiene si se equivoca
```

Un ruling equivocado cuesta re-trabajo que el humano puede ver y deshacer; una
sesion estacionada en una pregunta le cuesta el dia entero y no compra nada.

Solo cuatro condiciones justifican detenerse y preguntar, y ninguna otra:

1. Una operacion irreversible o destructiva.
2. Una accion sensible a seguridad (secretos, credenciales, superficies de ataque).
3. Un efecto fuera del worktree que por convencion se consulta antes: un merge,
   un push a una rama compartida, una publicacion.
4. Un plan tan roto que todo camino adelante es adivinar.

Para esos casos: detenga y pregunte. "Continuo?" y los resumenes de progreso no
existen: si el humano le pidio ejecutar el plan, ejecutelo.

## El libro mayor

Cada plan tiene su propio directorio de trabajo (con sus briefs, reportes y
paquetes de revision). El libro mayor es su mapa de recuperacion; las
decisiones y los menores diferidos no viven en git, solo aqui.

Formato: la primera linea es la identidad del plan; el resto se agrega al
avanzar:

```
# Libro mayor — plan: <ruta del archivo de plan>
Task <N>: complete (commits <base7>..<head7>, revision limpia)
Task <N>: complete (commits <base7>..<head7>, <K> en espera)
Ruling: <que decidio> — por que — costo
Task <N>: minor (diferido): <una linea>
Task <N>: pregunta abierta: <pregunta> — <destinatario>
Task <N>: ronda de arreglo <R>/<tope> (<X> resueltos, <Y> abiertos; commits <a7>..<b7>)
```

Despues de una compactacion, confie en el libro mayor y en `git log`, no en su
propio recuerdo.

## El ciclo por tarea

1. Anote BASE (`git rev-parse HEAD`) antes de despachar: el paquete de revision
   y los diffs de cada ronda lo necesitan.
2. Despache UN implementador nuevo con la plantilla
   [references/implementador.md](references/implementador.md). El despacho
   describe una tarea, no la historia de la sesion; los valores exactos viajan
   en el brief y los reportes viajan como archivos. Nunca despache dos
   implementadores en paralelo (conflictos).
3. Maneje el reporte: `DONE` sigue a revision; `DONE_WITH_CONCERNS`,
   `BLOCKED` y `NEEDS_CONTEXT` se atienden con contexto o con un ruling antes
   de re-despachar.
4. Genere el paquete de revision (lista de commits, stat y diff completo con
   contexto, de BASE a HEAD, en un archivo que nunca entra a su propio
   contexto) y despache el revisor de tarea con la plantilla
   [references/revisor-tarea.md](references/revisor-tarea.md). Nunca despache
   un revisor sin archivo de diff, y nunca use `HEAD~1` como BASE.
5. Si la revision reporta incumplimiento de especificacion o hallazgos
   Critical/Important: bucle de arreglo. Lea
   [references/bucle-correccion.md](references/bucle-correccion.md) antes de
   cada ronda, aunque ya lo haya leido en esta sesion.
6. Con la revision limpia (o todo hallazgo abierto en espera con ruling),
   agregue la linea de completado al libro mayor, marque la tarea hecha y siga.

La auto-revision del implementador nunca reemplaza la revision por tarea: se
exigen las dos.

La revision es de ojos frescos: el revisor ve solo lo escrito (brief, diff,
libro mayor), nunca la conversacion que produjo el plan; ve
[references/revision-a-ojos-frescos.md](references/revision-a-ojos-frescos.md).
Una revision es retroalimentacion, no prueba.

## Reglas del bucle de arreglo

- Una ronda = un despacho de arreglo + una re-revision acotada al arreglo.
- Tope: 5 rondas por tarea. Rondas 1-3: reanude al implementador original con
  los hallazgos textuales (si su plataforma no puede mensajear un agente vivo,
  despache un implementador nuevo con brief, reporte y hallazgos). Rondas 4-5:
  implementador nuevo en un modelo al menos un nivel mas capaz.
- Antes de re-despachar al revisor, confirme que el reporte de arreglo trae los
  tests que cubren lo cambiado, el comando y la salida.
- La re-revision verdicta cada hallazgo ADDRESSED o NOT ADDRESSED y solo marca
  danos nuevos dentro del diff del arreglo. Observaciones fuera de alcance van
  al libro mayor como menores diferidos; nunca extienden el bucle.
- Nunca arregle hallazgos usted mismo en la sesion controladora: contamina su
  contexto y se salta la revision.
- Al llegar al tope, deje de despachar y adjudique usted cada hallazgo abierto:
  errado o discutible, en espera con ruling; real sin nada que dependa de el,
  diferido con ruling; real y estructural, el cambio minimo que desbloquea,
  anotado como `Ruling:` y llevado al despacho de la tarea siguiente. Todo
  adjudicacion es una entrada del libro; el descarte silencioso esta prohibido.

## Revision final de la rama

Con todas las tareas completas, ejecute una revision amplia de toda la rama
contra la especificacion, en el modelo mas capaz disponible. Apunte esa revision
al libro mayor: la lista de reglas y de menores diferidos es su lista de
triage para decidir que debe entrar antes de integrar.

## Portabilidad de acciones

Las acciones que esta skill nombra ("despachar un subagente", "editar archivo",
"mantener la lista de tareas") se resuelven con herramientas distintas en cada
CLI (Claude Code, Codex, OpenCode v1/v2, Antigravity). No invente nombres de
herramientas: consulte el mapeo accion-herramienta de la documentacion del
repositorio y, si su sesion difiere, mande la lista real de herramientas de su
sesion.

## Errores tipicos

| Excusa | Realidad |
|---|---|
| "Cumplimiento de spec casi completo" | Hallazgos de spec = no esta listo. Arreglo o tope con adjudicacion: esas son las dos salidas. |
| "Lo arreglo yo, despachar es lento" | El arreglo del controlador contamina su contexto y se salta revision. Reanude al implementador. |
| "Una ronda mas y converge" | Pasado el tope no converge: el fallo es estructural. Adjudique. |
| "El arreglo era chico, me salto la re-revision" | Los arreglos sin revisar son como aterrizan las regresiones. |
| "El implementador trajo su propio revisor" | Asiento duplicado al costo completo; su veredicto no cuenta en el proceso. |
| "El libro mayor es burocracia" | El libro mayor es lo que sobrevive a la compactacion. |

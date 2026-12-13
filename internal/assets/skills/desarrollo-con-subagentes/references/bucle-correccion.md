# El bucle de arreglo

Parte de `desarrollo-con-subagentes`. Se activa cuando la revision de tarea
reporta incumplimiento de especificacion, un hallazgo Critical o Important, o
un item no-verificable que usted confirmo como brecha real.

Antes de que el bucle empiece, dos rutas salen de el de inmediato:

- Los hallazgos Minor se registran en el libro mayor sobre la marcha
  (`Task <N>: minor (diferido): <una linea>`) y la revision final de la rama
  recibe esa lista para triage: los menores nunca entran al bucle. Una lista
  que nadie lee es un descarte silencioso.
- Un hallazgo etiquetado "mandado por el plan", o cualquier hallazgo que
  contradiga lo que el texto del plan exige, es suyo de resolver: pese el
  hallazgo contra el texto del plan, decida con la especificacion como
  autoridad obligante y registre el ruling en el libro antes de actuar. No
  descarte el hallazgo porque el plan lo manda, ni despache un arreglo que
  contradice el plan sin ruling registrado.

Todo lo demas entra al bucle.

## Reglas del bucle

**Una ronda = un despacho de arreglo + una re-revision acotada.** Tope de cinco
rondas por tarea.

**Rondas 1-3: reanude al implementador original.** Envielo con los hallazgos
abiertos textuales. Su contexto esta intacto: conoce la tarea, el codigo y sus
propias decisiones. Si su plataforma no puede enviar otro mensaje a un
subagente vivo, despache un implementador nuevo llevando la ruta del brief, la
del reporte y los hallazgos: el archivo de reporte es la memoria persistente
en cualquiera de los dos caminos.

**Rondas 4-5: despache un implementador nuevo en un modelo al menos un nivel
mas capaz**, con el brief, el reporte, los hallazgos y este encuadre: "Un
implementador previo intento esta tarea [N] veces; usted la toma ahora. Lea el
reporte para ver que se probo". Un bucle que sobrevive a tres reanudaciones
suele significar que el implementador no puede ver su propio problema: ojos
nuevos y subida de capacidad en un solo movimiento.

**En cada ronda, en ambos caminos:** el implementador arregla, re-corre los
tests que cubren el codigo cambiado, agrega su reporte de arreglo al mismo
archivo de reporte y responde con el contrato corto de status. Antes de
re-despachar al revisor, confirme que el reporte de arreglo trae las tres
piezas: tests que cubren, comando corrido y salida. Nombre los archivos de
test que cubren en el mensaje de arreglo: un arreglo de una linea no necesita
la suite completa.

**La re-revision es acotada.** Genere el paquete de revision desde FIX_BASE
(el head que vio la revision anterior) hasta HEAD y despache un revisor nuevo
con la lista de hallazgos, el brief, el reporte y la ruta del diff. El
re-revisor verdicta cada hallazgo ADDRESSED o NOT ADDRESSED y solo marca danos
nuevos dentro del diff del arreglo. Danos nuevos Critical/Important en el diff
de arreglo se suman a la lista de hallazgos abiertos. Observaciones fuera de
alcance van al libro mayor como menores diferidos: nunca extienden el bucle.

**Despues de cada ronda**, agregue al libro mayor:

```
Task <N>: ronda de arreglo <R>/5 (<X> resueltos, <Y> abiertos — <hallazgos en una linea>; commits <a7>..<b7>)
```

Nunca arregle hallazgos usted mismo en la sesion controladora: su contexto
queda limpio para coordinar, y el arreglo del controlador se salta la
revision.

## El cortacircuitos

Cuando la re-revision de la ronda 5 deja hallazgos abiertos, deje de
despachar. Adjudique usted cada hallazgo abierto: usted tiene el plan y el
contexto entre tareas que al revisor le falta.

- **El revisor se equivoca, o el punto es discutible:** deje el hallazgo en
  espera — `Task <N>: en espera — <hallazgo> — Ruling: <por que el codigo
  queda como esta>`. La revision final ve las dos partes.
- **Real, pero nada posterior depende de el:** en espera igual, con un ruling
  que diga que es real y queda diferido.
- **Real y estructural**: una tarea posterior construye sobre el, o revela un
  defecto del plan: decida el cambio minimo que desbloquea el trabajo
  dependiente, registre `Task <N>: Ruling: <hallazgo> — <que decidio y por
  que>` y llevelo al despacho de la tarea siguiente. Dejar en espera
  silenciosamente un fallo estructural deja que toda tarea posterior construya
  sobre el.

Adjudique solo en el tope: adjudicar antes para cerrar el bucle es pre-juzgar
con otro nombre. Toda adjudicacion es una entrada del libro mayor; el descarte
silencioso esta prohibido.

Si el defecto deja todo camino adelante como una adivinanza, ese es el caso 4
de "Decisiones, no bloqueos": detenga y pregunte al humano.

---

Fuente: adaptado de obra/superpowers (MIT),
`skills/subagent-driven-development/references/fix-loop.md`.

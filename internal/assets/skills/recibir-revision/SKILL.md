---
name: recibir-revision
description: Disciplina para recibir comentarios de revisión (humanos o de agentes): verificar antes de implementar, pedir aclaración si algo no se entiende, objetar con evidencia cuando corresponde e implementar de uno en uno con test. Usar cuando llegue feedback sobre un diff, PR o informe y haya tentación de aplicar todo sin pensar. (code review feedback, aplicar comentarios, respuesta a revisión)
---

# Recibir revisión sin obedecer a ciegas

Un comentario de revisión es una hipótesis sobre tu diff, no una orden. Tu trabajo es verificarla contra el código real y responder con evidencia, no con asentimiento performático.

## Antes de tocar código

1. **Lea el comentario completo y el diff citado.** Ubique el archivo:línea exacto que cuestiona.
2. **Reproduzca o verifique la afirmación.** Si dice «esto falla con X», corra el caso. Si dice «esto no sigue el patrón Y», cite el patrón real del repo (archivo:línea del precedente).
3. **Clasifique:**
   - Válido y claro → implementar.
   - Válido pero con mejor forma → implementar la forma correcta y explicar el delta en una línea.
   - Incorrecto o basado en un supuesto falso → objetar con la evidencia (salida de comando, línea del código, doc oficial). Nunca «tienes razón» sin verificar.
   - Ambiguo («mejorar esto», «revisar performance») → pedir aclaración concreta antes de codificar. No adivine el alcance.
4. **Separe feedback válido de preferencias de estilo.** Estilo del repo manda sobre gusto personal, incluido el del revisor.

## Al implementar

- **De uno en uno, con su test.** Cada comentario aplicado con su verificación (test que falla antes y pasa después, o comando equivalente). Nada de «arreglé todo de una».
- **YAGNI:** si el comentario pide una abstracción para un solo uso, una interfaz «por si acaso» o un helper sin segundo llamador, objételo con el principio: complejidad sin consumidor real. Proponga la versión simple.
- **No rompa lo que el comentario no vio.** Vuelva a correr la suite relevante completa tras el lote, no solo el test del comentario.
- **No deshaga decisiones del autor sin evidencia nueva.** Si el diff original eligió X por una razón documentada (ADR, comentario, test), el comentario nuevo debe traer evidencia más fuerte para cambiarla.

## Cómo responder

- Por comentario: qué verificó, qué cambió (archivo:línea) o por qué no aplica, con la evidencia en una o dos líneas.
- Si objetó algo y el revisor insiste sin evidencia nueva, escale con datos (benchmark, salida, spec) o pida decisión explícita del humano dueño del repo. No implemente a ciegas «porque insistió».
- Cierre con la verificación corrida (comando + exit), nunca con «listo».

## Trampas frecuentes

- **Asentimiento vacío:** «¡Buen punto!» seguido de un cambio que no verificaste. Prohibido.
- **Cambiar de tema:** el comentario era sobre seguridad y respondes con estilo. Responda lo preguntado.
- **Todo de una:** aplicar 9 comentarios en un commit gigante sin tests intermedios. Inrevisable e intransitable si algo falla.
- **Obedecer al bot:** un agente revisor (o el OCR) también puede equivocarse; su reporte es evidencia a verificar, no autoridad. Si contradice al código, gana el código.

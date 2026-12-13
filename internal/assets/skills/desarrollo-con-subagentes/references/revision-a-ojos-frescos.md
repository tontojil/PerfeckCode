# Ojos frescos

Una revision de ojos frescos es un revisor que ve SOLO lo escrito: el plan, el
brief, el diff, el libro mayor. Nunca ve la conversacion, el chat ni el
historial de sesion que produjo esos artefactos.

**Por que:** quien escribio el plan acumula contexto que el texto no conserva:
supuestos implicitos, acuerdos de pasillo, atajos que "ya se discutieron". Un
plan que solo tiene sentido para quien lo escribo les parece completo a todos
los que compartieron esa conversacion, y falla en cuanto un lector nuevo lo
ejecuta. El revisor de ojos frescos no puede heredar esos presupuestos: si el
plan depende de algo que no esta escrito, ese algo es el defecto que la
revision existe para cazar, y el revisor lo alza.

**Reglas del controlador:**

- Despache el revisor con solo los archivos escritos (brief, reporte,
  paquete de revision, restricciones globales) y nada mas.
- No resuma la conversacion al revisor "para darle contexto": el resumen
  reinyecta los presupuestos implicitos que la revision busca.
- Cuando el revisor pregunte por algo que no esta escrito, no responda de
  memoria: anote el hallazgo, escriba lo que falta en el artefacto y re-revise.

**Limite, dicho en serio:** una revision es retroalimentacion, no prueba. Un
veredicto limpio de ojos frescos no certifica que el plan o el cambio esten
bien: solo dice que un lector sin contexto extra no encontro defecto. La
prueba sigue siendo el codigo corriendo con sus tests y su evidencia.

---

Fuente del metodo: google/elephant-goldfish-model (Apache-2.0), atribuido en
el `NOTICE.md` de esta skill. Se adapto el metodo, no la prosa: ningun texto
se copio del proyecto original.

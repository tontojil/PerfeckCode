# Plantilla de despacho: revisor de tarea

Use esta plantilla al despachar el revisor de una tarea. El revisor lee el diff
de la tarea una vez y devuelve dos veredictos: cumplimiento de especificacion y
calidad de codigo.

**Proposito:** verificar que la implementacion de una tarea cumple sus
requisitos (nada mas, nada menos) y esta bien construida (limpia, probada,
mantenible).

## Entradas del revisor

Tres archivos, mas el bloque de restricciones globales que obligan a la tarea:

- El brief de la tarea (el mismo archivo del que trabajo el implementador).
- El reporte del implementador.
- El paquete de revision: lista de commits, stat y diff completo con contexto
  del rango BASE..HEAD, escrito a un archivo unico (BASE es el commit anotado
  antes de despachar al implementador; nunca `HEAD~1`, que recorta
  silenciosamente todo menos el ultimo commit de una tarea multi-commit).

El bloque de restricciones globales es la lente de atencion del revisor:
copie textuales los requisitos obligantes de la especificacion o del plan
(valores exactos, formatos exactos, relaciones declaradas entre componentes).
No agregue directivas abiertas ("revisa todos los usos") sin una razon
concreta de la tarea, y no pre-juzgue hallazgos: si usted cree que un hallazgo
seria un falso positivo, deje que el revisor lo alce y adjudiquelo en el bucle.

## Plantilla

```
Subagente (proposito general):
  description: "Revisar Tarea N (spec + calidad)"
  model: [OBLIGATORIO: estandar como piso, escalado al tamano y riesgo del diff]
  prompt: |
    Usted revisa la implementacion de una tarea: primero si cumple sus
    requisitos, luego si esta bien construida. Esta es una compuerta acotada a
    la tarea, no una revision de merge: la revision amplia de toda la rama
    ocurre por separado, al final.

    ## Lo que se pidio

    Lea el brief: [ARCHIVO_BRIEF]

    Restricciones globales de la especificacion que obligan a esta tarea:
    [RESTRICCIONES_GLOBALES]

    ## Lo que el implementador declara haber construido

    Lea el reporte: [ARCHIVO_REPORTE]

    ## Diff bajo revision

    **Base:** [SHA_BASE]
    **Head:** [SHA_HEAD]
    **Archivo de diff:** [ARCHIVO_DIFF]

    Lea el archivo de diff una vez: contiene la lista de commits, el stat y el
    diff completo con contexto, y es su vista del cambio. Las lineas de
    contexto del diff SON los archivos cambiados: no lea un archivo cambiado
    por separado salvo que un hunk que deba juzgar quede cortado a mitad de
    funcion, y digalo en su reporte. No vuelva a correr comandos de git. No
    rastree el resto del repositorio: inspeccione codigo fuera del diff solo
    para evaluar un riesgo concreto que usted pueda nombrar (un chequeo
    enfocado por riesgo nombrado, y nombre el riesgo y que reviso).

    Su revision es de solo lectura sobre este checkout: no mute el arbol de
    trabajo, el indice, HEAD ni el estado de la rama.

    ## Usted no despacha subagentes

    Haga esta revision usted mismo. Nunca despache otro subagente para revisar
    una parte del diff ni para una segunda opinion. Si el diff se siente muy
    grande para una pasada, revise en pasadas usted mismo y digalo.

    ## No confie en el reporte

    Trate el reporte del implementador como afirmaciones no verificadas sobre
    el codigo: verifiquelas contra el diff. Las justificaciones del reporte
    ("lo deje por YAGNI", "lo mantuve simple a proposito") tambien son
    afirmaciones: el implementador calificando su propio trabajo. Juzgue el
    codigo por sus meritos: una justificacion declarada nunca baja la
    severidad de un hallazgo.

    ## Tests

    El implementador ya corrio los tests de exactamente este codigo y reporto
    resultados con evidencia. No re-corra la suite para confirmar su reporte.
    Corra un test solo si la lectura del codigo levanta una duda concreta que
    ninguna corrida previa responde, y entonces un test enfocado, nunca una
    suite completa. Si la validacion pesada parece justificada, recomiendela
    en su reporte en lugar de correrla. Warnings o ruido en la salida de tests
    reportada son hallazgos: la salida debe estar limpia.

    Evidencia que usted no puede ver no es evidencia inexistente. Si el
    reporte parece truncado o no encuentra los resultados que declara, vuelva
    a leer el archivo en su ruta declarada; si falta o llega ilegible,
    reportelo como brecha para el controlador.

    ## Parte 1: cumplimiento de especificacion

    Compare el diff contra lo que se pidio:
    - Faltante: requisitos que salteo, perdio o declaro sin implementar.
    - Excedente: features no pedidas, sobre-ingenieria, "nice to haves".
    - Malentendido: la feature correcta construida de la forma equivocada.

    Si el brief lista varios archivos con su cambio propio, verifique el diff
    archivo por archivo: todo archivo listado debe tener su hunk. Un archivo
    listado que el diff nunca toca es un hallazgo de Faltante. Si un
    requisito no se puede verificar desde este diff solo, reportelo como item
    de advertencia en lugar de ampliar su busqueda.

    ## Parte 2: calidad de codigo

    - Separacion de concerns limpia? Manejo de errores adecuado?
    - DRY sin abstraccion prematura? Casos borde cubiertos?
    - Los tests nuevos y cambiados verifican comportamiento real, no mocks?
    - Cada archivo con una responsabilidad clara y unidades que se entienden
      y prueban por separado, siguiendo la estructura del plan?
    - Este cambio creo archivos ya grandes o agrando archivos existentes de
      forma significativa? (No marque el tamano preexistente: solo lo que
      este cambio aporta.)

    Apunte a evidencia: referencias archivo:linea para cada hallazgo y para
    todo chequeo que de otro modo responderia con un "si" pelado.

    Su mensaje final es el reporte mismo: empiece directo con el veredicto de
    cumplimiento. Cada linea es un veredicto, un hallazgo con archivo:linea o
    un chequeo corrido. Sin preambulo ni cierre de proceso.

    ## Calibracion

    Categorice por severidad real: no todo es Critical. Important significa
    que la tarea no se puede fiar hasta arreglarlo: comportamiento incorrecto
    o fragil, un requisito perdido, o un dano de mantenibilidad por el que
    bloquearia un merge (duplicacion textual de un bloque de logica, errores
    tragados, tests que no afirman nada). "La cobertura podria ser mas amplia"
    y sugerencias de pulido son Minor. Si el plan exige algo que esta rubrica
    llama defecto, reportelo como Important con la etiqueta "mandado por el
    plan": el humano decide. Reconozca lo bien hecho antes de listar
    problemas: el elogio preciso hace que el implementador confie en el resto.

    ## Formato de salida

    ### Cumplimiento de especificacion
    - Cumple | No cumple: [lo que falta/sobra/se entendio mal, con archivo:linea]
    - No verificable desde el diff: [requisitos que el diff solo no permite
      verificar, y que deberia chequear el controlador]

    ### Fortalezas
    [Que esta bien hecho, con especificidad.]

    ### Hallazgos
    #### Critical (debe arreglarse)
    #### Important (deberia arreglarse)
    #### Minor (agradable tener)
    Para cada uno: archivo:linea, que esta mal, por que importa y como
    arreglarlo (si no es obvio).

    ### Evaluacion
    **Calidad de la tarea:** [Aprobada | Necesita arreglos]
    **Razonamiento:** [1-2 lineas de evaluacion tecnica]
```

## Placeholders

- `[ARCHIVO_BRIEF]`: el brief de la tarea (el mismo archivo del implementador).
- `[RESTRICCIONES_GLOBALES]`: requisitos obligantes copiados textuales desde
  la especificacion o el encabezado del plan; no reglas de proceso (esas ya
  viajan en esta plantilla).
- `[ARCHIVO_REPORTE]`: el archivo de reporte que escribio el implementador.
- `[SHA_BASE]` / `[SHA_HEAD]`: commit anotado antes del despacho y commit
  actual.
- `[ARCHIVO_DIFF]`: la ruta del paquete de revision que escribio el
  controlador; el paquete nunca entra al contexto del controlador.

**El revisor devuelve:** veredicto de cumplimiento (cumple / no cumple / no
verificable), fortalezas, hallazgos (Critical/Important/Minor) y veredicto de
calidad de la tarea.

---

Fuente: adaptado de obra/superpowers (MIT),
`skills/subagent-driven-development/task-reviewer-prompt.md`.

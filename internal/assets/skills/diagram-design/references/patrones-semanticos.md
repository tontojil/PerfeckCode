# Patrones semanticos de comportamiento

Un patron semantico describe **que hace el sistema**; los 41 tipos visuales (seccion 2 de `SKILL.md`) describen **como se ordena la informacion**. Cuando conducta, estado, enforcement o riesgo son lo load-bearing, elija primero patron y despues su tipo visual mas cercano. Si ningun patron aplica, elija el tipo directo.

Use un patron primario por figura. Un segundo patron aporta a lo sumo una primitiva de apoyo; si ambos piden tratamiento completo, divida en panorama y detalle. Las etiquetas y los resultados deben quedar completos en un cuadro estatico.

## Tabla de ruteo

| El lector debe entender... | Patron semantico | Tipo visual mas cercano |
|---|---|---|
| Muchos arribos compitiendo por capacidad finita de servicio | Fan-in / cuello de botella | Data flow |
| Las mismas preguntas, entradas, control y salidas repetidas por etapa | Marco de etapas con slots semanticos | Process |
| Una conversacion suelta volviendose un artefacto estructurado durable | Entrada libre -> artefacto estructurado | Data flow |
| Por que dos decisiones de politica difieren y donde divergen primero | Trazas pareadas de evaluacion de politica | Flowchart |
| Que rutas cruzan una frontera de confianza y cuales estan bloqueadas | Camino pavimentado seguro | Architecture |
| Que controles aplican en cada superficie de enforcement | Catalogo de gobernanza / controles | Layer stack |
| Como las defensas reducen el riesgo y cuanto riesgo queda | Capas compensadoras de seguridad | Layer stack |
| En que subelementos se descompone un sistema, cada uno citable y rastreable | Descomposicion en bloques rastreables | Tree |
| Como un sujeto avanza por fases con esperas, reintentos y desenlaces | Mapa de fases de ciclo de vida | State Machine |
| Un problema acordado que necesita preguntas de investigacion y una integracion | Descomposicion de investigacion de problema | Dependency graph |

## 1. Fan-in / cuello de botella

- Cuando: varios productores convergen en un revisor, servicio, gate o recurso acotado; la historia depende del ritmo de llegada, la cola, la espera o la contrapresion.
- Primitivas: fuentes distintas; ingreso abanicado; cola ordenada con slots y conteo visibles; etiqueta de capacidad o ritmo de servicio; un punto de servicio acotado; resultados admitido y diferido o rechazado. Etiquete unidades (`8/hora`, `3 slots`), no solo "alto".
- Presupuesto: 5 fuentes maximo, 5 slots de cola, un cuello, dos resultados, 9 nodos primarios. Exceso de fuentes se agrega como cohorte con nombre.
- Anti-patrones: pipeline de ancho igual que oculta la contencion; flechas fundidas antes de poder rastrearlas; capacidad implicada solo por tamano de caja; pilas decorativas; animacion que cambia el orden; rojo como unico significado de sobrecarga.
- Fallback estatico: la cola final representativa, conteo y capacidad numericos, etiqueta del cuello y ambas rutas de resultado. La imagen fija debe mostrar por que el trabajo espera.
- Tipo mas cercano: Data flow; use Process cuando dominan las etapas de servicio, no las fuentes.

## 2. Marco de etapas con slots semanticos

- Cuando: un ciclo o modelo operativo repite las mismas preguntas semanticas en cada etapa, tipicamente Pregunta, Entrada, Gobernanza y Salida; la comparabilidad entre etapas pesa mas que el cronometraje de mensajes.
- Primitivas: encabezados de etapa ordenados; grilla de slots consistente; slots vacios o no aplicables explicitos; traspaso etapa a etapa; etiquetas de slot estables; una salida primaria por etapa. El orden de slots se conserva en todas las etapas.
- Presupuesto: 3 a 6 etapas, 3 a 4 clases de slot, 20 celdas pobladas maximo, 2 lineas por celda. Si una celda pide prosa, divida en detalle.
- Anti-patrones: cada etapa inventa su propio layout interno; el significado del slot codificado solo por posicion, sin etiquetas; precision falsa con docenas de celdas; confundir orden de etapa con carriles de ownership; achicar texto para caber en un canvas.
- Fallback estatico: la matriz completa etapa x slot con traspasos y entradas explicitas `—` o `No aplica`. El esquema se ensena sin revelado escalonado.
- Tipo mas cercano: Process; use Swimlane solo si las filas repetidas representan duenos, no slots semanticos.

## 3. Entrada libre -> artefacto estructurado

- Cuando: dialogo, notas, prompts o un pedido desordenado se elicitan, normalizan y escriben en un brief, ticket, registro, esquema u otro artefacto estructurado durable.
- Primitivas: enunciado o enunciados fuente; preguntas aclaratorias; pares campo/valor extraidos; una transformacion con nombre; el borde del artefacto durable; vinculos de procedencia de enunciados representativos a campos; estado faltante o desconocido.
- Presupuesto: 4 intercambios maximo, 6 campos del artefacto, una transformacion, 3 vinculos de procedencia. Muestre contenido representativo, no transcripcion.
- Anti-patrones: "magia de IA" destellando entre dos cajas; el artefacto dibujado como otra burbuja de chat; campos que aparecen sin fuente; certitud inventada para datos faltantes; animacion de tipeo como unica copia legible.
- Fallback estatico: un excerpt corto de la fuente junto al artefacto completado y etiquetado, con al menos un mapeo de procedencia y los campos desconocidos visibles.
- Tipo mas cercano: Data flow; use Process si la elicitacion tiene varios gates ordenados.

## 4. Trazas pareadas de evaluacion de politica

- Cuando: dos pedidos similares llegan a resultados distintos; el lector necesita estado regla por regla (`PASA`, `FALLA`, `OMITIDA`, `NO ALCANZADA`) y la primera divergencia.
- Primitivas: las mismas reglas ordenadas en ambas trazas; estado como texto y ademas simbolo o forma; entradas que difieren; resultados finales; marcador etiquetado de primera divergencia; distincion entre `OMITIDA` (flujo aplicable bypaseado a proposito) y `NO ALCANZADA` (la evaluacion termino antes).
- Presupuesto: exactamente 2 trazas, 3 a 6 reglas, una primera divergencia, 12 celdas de estado maximo, un resultado por traza. La prosa de regla larga va en notas.
- Anti-patrones: comparar dos flujos ordenados de forma independiente; puntos verdes o rojos sin palabras; tratar omitida y no alcanzada como sinonimos; resaltar toda diferencia; continuar una traza denegada como si las reglas posteriores hubieran corrido.
- Fallback estatico: todos los estados de regla y ambos resultados de una vez; la primera divergencia con llave o linea persistente y etiqueta.
- Tipo mas cercano: Flowchart para la logica de decision ordenada; use Sequence solo si los mensajes entre actores y el tiempo tambien pesan.

## 5. Camino pavimentado seguro

- Cuando: una arquitectura soportada crea una ruta acotada desde la ingesta o el build hasta el deploy; las fronteras de confianza, los momentos privilegiados, el ingreso permitido, el prohibido y el deploy aprobado versus bloqueado son el punto.
- Primitivas: fronteras de confianza etiquetadas; actores e identidades; ingreso permitido con etiqueta textual positiva; ingreso prohibido terminando en la frontera; ruta de deploy aprobada; ruta de bypass bloqueada; gate privilegiado; runtime aislado; destino de auditoria. Estilos de linea y simbolos de stop ademas del color.
- Presupuesto: 3 zonas de confianza, 8 componentes, 10 rutas, 2 rutas prohibidas, un gate privilegiado. El detalle de controles va a una figura catalogo aparte.
- Anti-patrones: caja dashed llamada "seguridad" sin semantica de ruta; flecha prohibida cruzando hacia la zona protegida; secretos o identidad implicados pero sin etiqueta; cada componente estilizado como confiable; un bypass que visualmente vuelve a empalmar con la ruta aprobada.
- Fallback estatico: todas las fronteras y ambas rutas, permitida y prohibida. Las rutas bloqueadas se detienen visiblemente antes de entrar o desplegar.
- Tipo mas cercano: Architecture.

## 6. Catalogo de gobernanza / controles

- Cuando: un inventario de controles debe entenderse por donde se hace cumplir: autoria, workspace, merge o CI, deploy o runtime, u otra superficie nombrada. Un checklist unico esconde los puntos de enforcement.
- Primitivas: grupos por superficie de enforcement; controles con nombre; actor de enforcement (`codigo`, `plataforma`, `humano`); momento (`escritura`, `merge`, `deploy`, `run`); ruta de excepcion o bypaseo; notacion de cobertura y gap.
- Presupuesto: 3 a 5 superficies, 3 a 7 controles por superficie, 24 controles en total, 3 atributos por control. Resuma conteos solo si la lista de items existe en otra parte.
- Anti-patrones: 35 pills diminutas; agrupar por temas vagos en vez de por punto de enforcement; mezclar aspiraciones con controles efectivamente aplicados; iconos sin nombre de control; afirmar defensa en profundidad sin mostrar cobertura de superficies.
- Fallback estatico: el catalogo agrupado completo con encabezados de superficie y etiquetas textuales de actor y momento; los gaps y excepciones se conservan.
- Tipo mas cercano: Layer stack; use DP security matrix cuando la comparacion dominante son permisos por rol, no superficies de enforcement.

## 7. Capas compensadoras de seguridad

- Cuando: ninguna capa es perfecta; cada defensa cubre un fallo dejado por la anterior y el riesgo residual debe reducirse, transferirse o persistir visiblemente a traves del stack.
- Primitivas: entrada de amenaza o riesgo ordenada; capas defensivas con nombre; la mitigacion de cada capa; la limitacion o escape explicito; portador del riesgo residual entre capas; riesgo residual final y su respuesta o consecuencia. Con etiquetas o medidas decrecientes, nunca solo area.
- Presupuesto: 3 a 5 capas, un hilo de riesgo primario, 2 mitigaciones por capa, una declaracion final de riesgo residual. Amenazas no relacionadas van en figuras separadas.
- Anti-patrones: implicar que la ultima capa hace el riesgo cero; losas opacas iguales sin propagacion; tratar auditoria como prevencion; achicar formas sin significado numerico o verbal; invertir orden prevencion-deteccion-recuperacion sin explicarlo.
- Fallback estatico: la cadena de propagacion completa: riesgo inicial -> mitigacion -> riesgo escapado en cada capa -> riesgo residual final y respuesta.
- Tipo mas cercano: Layer stack; use Nested cuando lo que carga el significado es contencion por fronteras, no compensacion ordenada.

## 8. Descomposicion en bloques rastreables

- Cuando: un sistema o producto se descompone en subelementos direccionables y citables uno por uno, con identificador estable al que un lector o un registro de cumplimiento o auditoria puede apuntar; el lector traza un bloque con su padre, lo que consume y produce, y el codigo que lo implementa. Describe estructura, no proceso; para secuencia de acciones use un patron que rutee a Flowchart o Swimlane.
- Primitivas: ID estable y punteado por bloque (ej. `PAY-001-02`) como badge compacto usando el chip de tipo del patron de caja de `SKILL.md`, nunca como etiqueta pegada al conector; nombre del bloque en frase nominal ("Fraud Screening"), no en frase verbo; la estructura padre-hijo usa el codo propio de Tree sin agregar semantica ni etiquetas de conector; a lo sumo una etiqueta corta de puerto de entrada y una de salida por bloque, en el slot de subetiqueta, solo si ambas caben; el registro completo del bloque (entradas, salidas, constraints, supuestos, ruta de implementacion) vive en atributos `data-block-*` del nodo, no como texto visible.
- Presupuesto: los topes propios de Tree (raiz mas 3 niveles, 5 por nivel) y el techo global de 9 nodos aplican igual; este patron no los sube. Jerarquia mayor se parte en un set de diagramas enlazados, uno por subsistema. A lo sumo un par de puertos por bloque; constraints y supuestos nunca son texto visible.
- Anti-patrones: cajas ICOM de cuatro lados con flechas Input/Control/Output/Mechanism; flechas de entrada o salida entre hermanos o primos (eso es trabajo de un dependency graph); nombres en frase verbo; badge de ID sin `data-block-id` correspondiente; renombrar sin reflejarlo en el registro; tratar el diagrama visible como el registro completo; etiquetar el conector del propio Tree con ID o nombre.
- Fallback estatico: este patron no tiene forma animada; siempre estatico. Todo badge, nombre y puerto visible debe ser legible en el cuadro unico.
- Tipo mas cercano: Tree. Nested con su cadena unica no muestra dos hijos de un padre; Dependency graph permite multi-padre y ciclos que aqui estan prohibidos; Architecture zonifica plano hasta 3 zonas.

## 9. Mapa de fases de ciclo de vida

- Cuando: un sujeto avanza por un conjunto pequeno de fases nombradas, mientras esperas, reintentos, cancelacion, recuperacion y desenlaces terminales pesan tanto como el camino feliz. Para el ciclo del sujeto, no para mensajes intercambiados entre actores.
- Primitivas: riel primario de fases de izquierda a derecha; 4 a 5 fases ordenadas; banda separada de interrupcion o recuperacion para esperas y reintentos; banda separada de desenlaces terminales; transiciones etiquetadas; cajas terminales distintas para cancelacion y fallo cuando ambos pueden ocurrir; marcadores opcionales de inicio y fin cuentan contra el presupuesto de transiciones.
- Presupuesto: 4 a 5 fases primarias, 2 estados de espera o recuperacion, 2 estados terminales, 9 estados en total, 10 transiciones. Alcanzado un techo, separe panorama de ciclo de vida de la logica de guardas densa.
- Anti-patrones: lifelines de actores o flechas de mensaje disfrazadas de fases; un intercambio request/response que pertenece a Sequence; cada guarda y evento de la implementacion; estados de interrupcion sobre el riel primario; cancelacion y fallo colapsados en un estado distinguible solo por color; un retry loop sin punto de reentrada etiquetado.
- Fallback estatico: el riel primario completo, cada estado de apoyo, ambos desenlaces terminales y todas las transiciones etiquetadas en un cuadro. Las posiciones y bandas distinguen avance, interrupcion y terminacion sin depender del color.
- Tipo mas cercano: State Machine; use Sequence cuando los mensajes entre actores o el cronometraje cargan la historia.

## 10. Descomposicion de investigacion de problema

- Cuando: un problema se acuerda a alto nivel pero todavia no es investigable; el lector necesita varias preguntas de investigacion, al menos una dependencia de informacion compartida o convergente, y una pregunta de integracion que decide que evidencia o test viene despues. Si la relacion dominante es dependencia de investigacion, aplique; si cada pregunta tiene exactamente un padre informativo y nada converge, use Tree directo.
- Primitivas: enunciado normalizado del problema visible dentro del SVG; 3 a 6 preguntas de investigacion con IDs estables; flechas de dependencia tipadas cuyo significado visible es "hallazgos requeridos por"; al menos una pregunta que consume hallazgos de mas de un predecesor; una pregunta focal de integracion; informacion conocida y desconocida visibles en una franja de anotaciones. Cada conector une fisicamente su caja origen y destino, con una punta en el destino. La dependencia compartida es lo que distingue este patron de un arbol de issues. Las soluciones propuestas quedan fuera de la descomposicion.
- Presupuesto: 6 preguntas de investigacion mas una de integracion, 9 aristas de dependencia, 4 capas de rango, sin ciclos. El nodo focal de integracion toma el rol de acento que en Dependency graph queda reservado al ciclo; el resto queda neutral. Vale ademas el presupuesto y las reglas de fan-in del propio tipo. Toda pregunta alimenta la de integracion, directa o transitoriamente.
- Anti-patrones: jerarquia de padre unico sin dependencia compartida o convergente; afirmar cobertura MECE o exhaustiva sin evidencia; opciones de solucion disfrazadas de preguntas de investigacion; vinculos sin etiqueta y de relacion ambigua; un ciclo presentado como orden de investigacion; varias preguntas de integracion compitiendo por el foco; inventar targets, baselines o hallazgos para completar el cuadro.
- Fallback estatico: el problema normalizado, cada pregunta y dependencia, las anotaciones de conocido y desconocido, y la pregunta de integracion en un cuadro estatico. El significado de la flecha queda visible sin movimiento ni color unico.
- Tipo mas cercano: Dependency graph, que ya posee capas aciclicas ordenadas, aristas dirigidas y fan-in; el patron especializa la semantica: los hallazgos viajan de preguntas prerrequisito a preguntas dependientes y la investigacion termina en una pregunta focal. Tree directo para descomposicion estricta de padre unico.

## Reglas de composicion

- El patron puede especializar primitivas de estado, frontera, cola o propagacion; el tipo elegido sigue siendo dueno del eje de pagina, la gramatica de conectores, el espaciado y sus limites propios.
- Aplique el mas estricto entre el presupuesto del patron y el del tipo visual. Las celdas y estados semanticos no autorizan a superar el objetivo de 9 nodos del panorama.
- Estados y resultados siempre con texto estable. Color, movimiento y posicion refuerzan el significado, jamas lo cargan solos.
- Animacion opcional es capa de presentacion, no otro patron.
- Marcado con atributos `data-block-*` o franjas de anotaciones es metadato del HTML, no texto visible: existe para trazabilidad, no reemplaza las etiquetas dentro del dibujo.

Adaptado de `cathrynlavery/diagram-design` v2.6 (MIT), `skills/diagram-design/references/semantic-patterns.md`. Ver `NOTICE.md`.

# Playbook de Investigacion

Proposito: producir un mapa de cobertura acotado donde cada dominio en alcance esta inspeccionado o excluido con razon, y rankear solo candidatos respaldados por evidencia de contrato. Requerido en toda auditoria amplia y en trabajo focalizado con arquitectura dinamica o sustitucion de dependencias.

## Construir el mapa de cobertura

Empiece por las superficies de produccion mas grandes o centrales y particione el sistema por responsabilidad, no por tipo de archivo. Dominios tipicos:

- entrypoints, orquestacion y control de runtime;
- APIs publicas, comandos, configuracion y seleccion de features;
- estado de dominio, caches, eventos y transiciones de ciclo de vida;
- persistencia, schemas, migraciones, replay y compatibilidad;
- protocolos, plugins, inyeccion de dependencias, reflexion y generacion de codigo;
- ejecucion en primer y segundo plano, workers, procesos y ownership de recursos;
- paquetes, adapters, ejemplos, scripts, tests, snapshots y documentacion.

Adapte los dominios al repositorio. Por cada dominio registre: entrypoints inspeccionados, caminos de produccion centrales leidos, busquedas corridas, historial o decision records consultados y puntos ciegos sin resolver. La pasada de cobertura termina cuando cada dominio en alcance esta inspeccionado o excluido con razon.

Si el ancho justifica investigacion en paralelo y el usuario la autorizo, asigne a cada worker un dominio sin solapamiento y exija el mismo registro de prueba. Agregue por confianza y frontera de ownership, no por orden de llegada ni conteo bruto.

## Cazar cargas de mantenimiento

Lentes para generar leads:

- **Contrato dormido:** un export, hook, evento, opcion, paquete, campo de protocolo o comando sin consumidor de produccion actual.
- **Verdad partida:** multiples estados, resumenes, caches, formatos o familias de eventos codifican un mismo hecho y deben quedar sincronizados.
- **Flexibilidad sin dueno:** una abstraccion, fallback, estrategia, flag o punto de extension promete posibilidades que ningun camino del producto ejerce hoy.
- **Capa relevo:** un wrapper, paquete, servicio o ruta que reenvia comportamiento sin reducir acoplamiento ni establecer una frontera.
- **Maquina de estados paralela:** flags, promesas, colas, sentinels, controladores o callbacks que describen la misma transicion.
- **Teatro de frontera:** validacion, copia, rollback o defensa de objetos hostiles en un traspaso confiado en vez de una frontera real de confianza u ownership.
- **Infraestructura local:** parsing, retry, framing, matching, diffing, scheduling o coleccion hechos a mano que duplican una feature de plataforma o dependencia adecuada.
- **Arrastre de soporte:** tests, ejemplos, snapshots, expectativas generadas o documentacion son la unica razon por la que una superficie sin uso sigue viva.
- **Fosil de feature:** la implementacion fue abandonada o removida, pero schema, configuracion, tests, logica de compatibilidad o design records conservan su contorno.

No confunda parecido visual con duplicacion: implementaciones independientes pueden probar una interfaz, aislar dominios de fallo, proteger duenos distintos o sostener contratos de compatibilidad distintos.

## Escalera de evidencia

Clasifique cada lead por la evidencia mas fuerte alcanzada:

1. **Smell:** complejidad, duplicacion o torpeza visible.
2. **Lead estatico:** una busqueda o analizador reporta uso nulo o limitado.
3. **Mapa de consumidores:** cada hit del repo esta clasificado y se leyeron los llamadores y llamados relevantes.
4. **Prueba de contrato:** carga dinamica, uso externo, persistencia, compatibilidad, ownership e historial de decisiones de arquitectura resueltos.
5. **Prueba de comportamiento:** un check decisivo y su camino de recuperacion muestran que expondria un cambio incorrecto.

Smells y leads estaticos no son autoridad de borrado. La aplicacion de alta confianza normalmente exige prueba de contrato y prueba de comportamiento.

## Clasificar consumidores

Clasifique cada hit en vez de contarlos:

- **Runtime:** codigo enviado, configuracion operacional, migraciones, loaders, scripts de deploy y entrypoints reales.
- **Soporte:** tests, documentacion, comentarios, snapshots, ejemplos probados como ilustrativos y expectativas generadas.
- **Incierto:** fixtures, exports publicos, ejemplos que pueden duplicar caminos de smoke, registros de plugins, reflexion, imports diferidos, dispatch por string, manifiestos, codigo generado y consumidores externos del paquete.

Busque simbolos exactos y sus formas alternativas de llamada, nombres de archivo y paquete, claves de configuracion y entorno, strings de eventos y protocolo, nombres de campos serializados, identificadores de registro y ejemplos de documentacion. Lea el flujo de control circundante: el conteo de hits no establece semantica. Si el consumo externo no puede acotarse, declare la incertidumbre y baje la confianza.

## Leer el historial como evidencia de las decisiones

Use blame, log, pull requests, issues, ADRs, RFCs y comentarios para responder: que fallo, requisito o plan futuro introdujo esta superficie; esa condicion sigue existiendo; que artefacto actual responde por la decision; que evidencia nueva pesa mas que la razon original; que capacidad seria cara de restaurar. Una fecha vieja o un archivo silencioso son solo pistas de descubrimiento; una alternativa historica rechazada puede seguir valiendo si previene un error recurrente.

## Evaluar dependencias de reemplazo

Una feature de libreria estandar o una dependencia mantenida puede reducir responsabilidad local, pero solo cuando retira mas obligaciones de las que agrega. Compare semantica exacta, comportamiento residual sin soporte, mantenimiento y adopcion, cadencia de release, postura de seguridad, huella transitiva, compatibilidad de plataformas, costo de migracion, tamano del wrapper, tests dedicados que se retiran y exposicion de supply chain. Prefiera facilidades de la plataforma, luego dependencias ya presentes, y una dependencia nueva solo cuando la reduccion neta de ownership es clara. Un wrapper que conserva la mayoria de la politica local delegando una primitiva chica no es una simplificacion: registre el contrato residual.

## Rankear sin maquillar el resultado

Puntue por separado: confianza en alcanzabilidad y evidencia de contrato; radio de explosion y reversibilidad; conceptos de mantenimiento retirados; comportamiento u opcionalidad observable entregada; fuerza de validacion; costo de implementacion y migracion. No premie lineas borradas, conteo de candidatos ni alcance dramatico. Ningun candidato seguro es un resultado valido con evidencia.

Adaptado de [tt-a1i/archify](https://github.com/tt-a1i/archify) (MIT); ver `NOTICE.md`.

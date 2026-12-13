# Ejemplos de Decision y Trampas Comunes

Estos ejemplos generalizan problemas de mantenimiento observados. No son soluciones obligatorias ni umbrales universales.

## Salida automatica y snapshots

**Situacion:** un test exige una secuencia exacta de coordenadas de ruta elegidas automaticamente; una ruta valida mas corta lo hace fallar.

Separe lo que el usuario escribio (puertos, posiciones, caminos) de lo que el algoritmo eligio. Las elecciones automaticas suelen verificarse por conectividad, direccion de puertos, evitacion de obstaculos, legibilidad o trabajo acotado; conserve las restricciones explicitas. Verifique la asercion contra una alternativa valida y contra la ruta mala original.

Algunos snapshots siguen valiendo: serializacion publica, bytes de protocolo, consistencia de codigo generado y salida deterministica prometida exigen comparacion exacta. Regenerar golden files prueba consistencia, no calidad visual.

## Matrices de reglas compartidas

**Situacion:** 22 iconos se renderizan cada uno por cinco entrypoints.

Si los entrypoints comparten la funcion de dibujo y las reglas, ejercite el catalogo completo por un camino real y conserve default, override, ocultamiento y casos especiales locales en cada entrypoint. Revise schema, preprocessing y ramas de layout; conserve las combinaciones con manejo distinto. Nombres de parametro identicos no justifican cortar el producto cruzado.

El mismo razonamiento aplica a locales, proveedores, codecs y versiones de runtime: distinga reglas compartidas de interacciones reales. Declare las combinaciones que ya no se recorren en vez de afirmar cobertura identica.

## Aserciones de fuente y reglas de arquitectura

**Situacion:** un test que impide que falten archivos de release solo busca nombres de archivo en el codigo fuente.

Un check mas fuerte quita o des-versiona las entradas requeridas en un repositorio temporal y observa el rechazo explicito sin creacion de salida. Si la proteccion de comportamiento ya existe, quite la asercion de fuente sin agregar reemplazo solo para conservar el conteo de tests.

Los checks estaticos pueden imponer restricciones reales de arquitectura o seguridad, como prohibir imports de base de datos en una capa restringida o excluir archivos de un paquete de release. Revise relaciones de dependencia o hechos del artefacto, no formato de imports, nombres privados ni conteos incidentales.

## Fallos y supuestos compartidos

**Situacion:** la implementacion y los tests generados por IA concuerdan, pero el resultado de negocio es incorrecto.

Este es el modo de falla que motiva la skill: cuando el mismo agente escribe implementacion y tests, ambos pueden heredar el mismo supuesto equivocado y el suite queda verde dos veces sobre un error. Establezca la expectativa desde ejemplos de usuario, fixtures de compatibilidad o un calculo independiente; copiar el algoritmo de produccion para generar el valor esperado no es un oraculo. Identifique el error observable que la regresion debe atrapar.

**Situacion:** un test historico falla.

Compare contra el baseline en el mismo entorno para separar fallos preexistentes de regresiones. Requisitos cambiados piden contratos y aserciones actualizados; regresiones de producto piden fix de implementacion; fallos de entorno piden reparar el entorno y reportarlo visible. Un test engorroso no es por si solo una razon para ignorar su fallo.

## Esperas inestables y performance

**Situacion:** un test asincrono falla intermitente y pasa con retry.

Prefiera senales reales de readiness y revise ownership y limpieza. Distinga una carrera de producto de un supuesto de timing del test. Los timeouts deben reflejar el plazo protegido y el entorno: el timeout de un test irrazonable puede ampliarse, mientras que un deadline contractual del producto sigue necesitando cobertura. Cuarentena con razon, proteccion de reemplazo y condicion clara de restauracion; no es un pass.

**Situacion:** compartir una pagina de navegador o un paquete extraido reduce el setup.

Revise storage, globals, timers, red, archivos y limpieza para aislar cada caso; arranque los casos de rechazo desde entradas limpias. El reuso no debe ocultar leaks cuando la limpieza es parte del comportamiento bajo test. Un caso mas rapido no prueba un pipeline paralelo mas rapido.

## Test doubles y capas de test

Tests baratos y controlables sirven para reglas puras e inyeccion de fallas. Rutas relativas empaquetadas, casing de filesystem, layout de navegador y lifecycles de proceso reales necesitan su entorno correspondiente. Conserve los caminos de integracion necesarios sin mandar cada regla por la UI o el CLI publico.

Un filesystem mockeado con exito no prueba soporte de Windows; tests de Chrome salteados no prueban aceptacion de navegador; capturas generadas no prueban legibilidad. Reporte estos reclamos por separado.

## Implementacion y revision pre-commit

**Fix de bug corriente:** encuentre la cobertura existente y extiendala con una entrada que reproduzca el fallo del usuario. No expanda la tarea a una reingenieria del sistema de tests.

**Cambio de copia o refactor interno equivalente:** reuse la proteccion existente y corra los checks afectados cuando haga falta. No fabrique aserciones de strings para darle a cada commit un test nuevo.

**Fallo raro de perdida de salida o permisos:** la baja frecuencia no es baja importancia. Mejore fixtures y scheduling conservando las aserciones que distinguen el fallo real.

**Pedido de feedback mas rapido:** prefiera checks dirigidos y evidencia existente aplicable. Acortar el loop local no elimina los checks de release requeridos ni autoriza a commitear, pushear o publicar.

Adaptado de [tt-a1i/archify](https://github.com/tt-a1i/archify) (MIT); ver `NOTICE.md`.

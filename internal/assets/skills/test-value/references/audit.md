# Auditar Pruebas Existentes

Proposito: mapear el costo real de la suite, elegir candidatos con mediciones y probar la frontera de cada corte. Para el modo Auditoria (solo lectura); con pedido de optimizacion, los mismos pasos autorizan cambios acotados.

## Mapear el costo

Confirme el workspace, el baseline de comparacion y los cambios sin commitear; lea los entrypoints de test y la configuracion de CI. Reuse logs actuales antes de recolectar mediciones que falten.

Para trabajo amplio, agrupe las pruebas por responsabilidad: comportamiento central del producto, algoritmos compartidos, integracion de entrypoints, comportamiento de navegador/plataforma, seguridad de filesystem y procesos, instalacion/distribucion, artefactos generados y seleccion en CI. Registre las areas no inspeccionadas: un corte exitoso no prueba que todo el proyecto este optimizado.

El costo incluye tiempo de ejecucion, investigacion de falsas alarmas, mantenimiento de fixtures, refactors bloqueados, reruns por flakiness y contencion de recursos. La ausencia de fallos historicos no prueba poco valor: una corrupcion de datos rara puede justificar proteccion cara.

Elija candidatos desde cuellos de botella medidos, falsas alarmas frecuentes o friccion de desarrollo actual. Evite razones de borrado predeterminadas, metas de cobertura o limites de tiempo universales. Un test caro fuera del loop diario puede costar menos que cientos de duplicados chicos en cada ciclo de feedback.

## Probar la frontera de un corte

Para reducciones sustanciales, deje un registro corto y revisable:

- **Carga:** costo de ejecucion o mantenimiento medido, o una falsa alarma concreta.
- **Proteccion existente:** el error real, los entrypoints y los caminos de implementacion.
- **Cambio:** borrado, consolidacion, asercion reescrita, reuso de fixtures o cambio de momento de ejecucion.
- **Evidencia sobreviviente:** como los tests restantes detectan el error; que combinaciones ya no se ejercen a proposito.
- **Verificacion:** comandos y resultados, tiempos comparables, fallos del baseline y entornos sin probar.

Prefiera cambios de bajo costo antes que un framework de tests nuevo, un grafo de dependencias dinamico o un runner en capas: la maquinaria de seleccion tambien crea obligaciones de mantenimiento. Introduzcala solo si las herramientas existentes no cubren una necesidad con evidencia.

## Seleccionar ejecucion por riesgo

Use la distribucion de riesgo del repositorio, no los nombres de comando de otro proyecto:

- **Feedback diario:** comportamiento publico central y regresiones afectadas.
- **Checks ampliados:** integracion relevante y consumidores de cambios compartidos.
- **Checks de plataforma y entrega:** riesgos distintos en navegadores reales, sistemas operativos, instalacion, empaquetado e identidad de release.
- **Verificacion completa:** cambios de infraestructura, impacto incierto o requisitos de release del proyecto.

Antes de reducir una matriz de plataformas, distinga un smoke de compatibilidad de runtime de los fallos propios de cada plataforma: un mock o la lista de comandos de un runner prueba dispatch, no comportamiento de rutas nativas.

Al cambiar la seleccion de tests afectados, revise archivos nuevos, renombres, borrados, dependencias compartidas y rutas desconocidas: una clasificacion fallida no debe convertirse en un skip silencioso. Respete los checks obligatorios; pedir feedback mas rapido no autoriza a cambiar branch protection ni politica de release.

## Trabajar en tandas

Complete cambio y verificacion de una frontera de responsabilidad antes de pasar a la siguiente. Estabilice mediciones inestables antes de afirmar mejoras de velocidad. Reuse verificacion no afectada por cambios posteriores: al quitar solo aserciones redundantes probadas, corra los checks de comportamiento sobreviviente o reuse resultados aplicables. Reducir el costo de los tests no debe producir un ritual de verificacion en crecimiento.

Al cerrar, identifique protecciones conservadas, combinaciones removidas a proposito y candidatos diferidos. Use una ubicacion de evidencia existente del repo cuando sirva, en vez de crear documentacion de gobernanza automaticamente.

Adaptado de [tt-a1i/archify](https://github.com/tt-a1i/archify) (MIT); ver `NOTICE.md`.

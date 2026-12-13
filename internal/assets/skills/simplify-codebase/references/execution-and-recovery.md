# Ejecucion y Recuperacion

Proposito: retirar cada obligacion probada por completo, validar el sistema sobreviviente en anillos que se ensanchan y dejar un camino de recuperacion proporcional a cada efecto secundario.

## Elegir un corte revisable

Prefiera una frontera de ownership de alta confianza antes que una tanda de limpieza mezclada. El cambio elegido debe retirar una obligacion completa y tener un check decisivo. Si la investigacion revela una decision de producto mas grande o una migracion mas amplia que lo autorizado, presente el plan rankeado y pida una confirmacion de alcance antes de aplicarlo.

Pause la aplicacion cuando queden consumidores dinamicos o externos sin identificar, cuando los datos almacenados no tienen historia de migracion, cuando fallos del baseline borran la senal esperada, cuando el corte cruza fronteras de ownership ajenas o cuando el rollback no es practico. En ese caso convierta el resultado en un informe de evidencia con la decision o el hecho exacto que falta.

## Retirar la obligacion en vertical

Siga el contrato de afuera hacia adentro y de vuelta. De cuenta de:

- declaracion publica, schema, ruta, comando, opcion o manifiesto;
- registro, dispatch, parsing y caminos de compatibilidad;
- implementaciones, adapters, estado, caches, eventos y limpieza;
- imports, exports, paquetes e inventarios de build y generados;
- migraciones, fixtures, ejemplos, documentacion y configuracion operacional;
- tests dedicados al comportamiento retirado y tests que protegen el contrato sobreviviente;
- dependencias y scripts que quedan innecesarios.

Borre el pegamento de compatibilidad cuando no exista obligacion de compatibilidad. Cuando existe, conservelo o provea una migracion explicita con condicion de fin. No reemplace dos representaciones por una nueva capa de sincronizacion.

Mantenga intactos los cambios ajenos del working tree. No commitee, pushee, publique ni despliegue, ni altere entornos protegidos, salvo autorizacion separada del usuario.

El corte esta estructuralmente completo cuando cada declaracion, consumidor, artefacto, dueno y obligacion de compatibilidad afectados queda cambiado, retenido a proposito con razon, o excluido explicitamente como fuera de alcance.

## Verificar en anillos que se ensanchan

1. **Residuo:** busque nombres, strings, rutas, formatos, flags y docs removidos.
2. **Check decisivo:** corra el test o probe minimo que fallaria si el corte fuera incorrecto.
3. **Check de lead:** re-corra el analizador o consulta que produjo el candidato original.
4. **Gates locales:** corra los comandos de tipos, lint, unit, integracion, build, generacion o smoke del paquete afectado.
5. **Gates del repositorio:** corra la suite amplia relevante cuando costo y alcance lo justifiquen.
6. **Comparacion de frontera:** compare salida publica, representacion persistida, comportamiento en el wire, ciclo operacional y comportamiento visible al usuario.
7. **Auditoria del diff:** revise cada archivo cambiado, integridad de whitespace, artefactos generados y cambios de lock de dependencias.

Si la simplificacion afirma un efecto de latencia, throughput, memoria, startup u otro de performance, agregue una medicion controlada antes/despues cuyo workload y entorno hagan significativa la afirmacion. Reporte cada gate por separado: un unit test verde angosto no prueba build, integracion, runtime, deploy ni aceptacion de usuario.

Si un check posterior falla, compare contra el baseline y decida si el fallo era preexistente, la implementacion esta incompleta o el candidato era estructural. Repare la tanda o revierta con el camino de recuperacion registrado. Conserve el check con sentido y revise la prueba en vez de debilitar el gate para que el borrado pase.

## Comprobante de operacion

```text
Alcance: frontera de ownership cambiada
Baseline: comandos y fallos preexistentes
Obligacion retirada: contrato, estado, capa o dependencia removida
Artefactos: archivos y salidas generadas cambiadas
Efecto neto realizado: conceptos, artefactos, lineas y dependencias removidas menos maquinaria de reemplazo o migracion agregada, donde sea medible
Comportamiento: observaciones preservadas y cambiadas a proposito
Verificacion: comandos, probes y resultados exactos
Riesgo residual: fronteras sin probar o incertidumbre externa
Candidatos retenidos: items de alto valor conservados y por que
Reversion: archivos o rango de commits para revertir y cualquier restauracion de datos/config requerida
```

El camino de reversion debe matchear los efectos secundarios: cambios de solo codigo fuente son reversibles por el diff; migraciones, paquetes publicados, deploys y datos durables requieren pasos de restauracion explicitos y autorizacion separada.

La tanda esta completa solo cuando el criterio de corte estructural, cada anillo de verificacion aplicable, la auditoria completa del diff y el comprobante estan satisfechos, o reportados como no disponibles con la limitacion de evidencia resultante.

Adaptado de [tt-a1i/archify](https://github.com/tt-a1i/archify) (MIT); ver `NOTICE.md`.

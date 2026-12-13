---
name: simplify-codebase
description: "Reducir entropia del codigo con autoridad explicita: auditoria o simplificacion autorizada de codigo muerto, estado duplicado, capas redundantes, compatibilidad obsoleta y sobre-ingenieria. No use para code review general, onboarding, refactor solo de estilo ni tuning de performance. (simplificar, entropia, codigo muerto, consolidar)"
---

# Simplificar Codebase

## Core Rule

**El objetivo es reducir la cantidad de conceptos y obligaciones que el codigo debe mantener coherentes; el conteo de lineas es evidencia de apoyo, no el objetivo. Una corrida exitosa puede concluir que la superficie inspeccionada ya esta justificada y no cambiar nada.**

## Modos: Survey antes que Change

Elija primero el modo de autoridad:

- **Survey** (auditoria de simplificacion, investigacion o busqueda de candidatos): solo lectura. Devuelve hallazgos rankeados con su evidencia y se detiene ahi. Un resultado valido es "no hay corte justificado con la evidencia disponible".
- **Change** (pedido explicito de simplificar, remover, consolidar o refactorizar): prueba cada corte, lo aplica dentro del alcance autorizado y valida el contrato sobreviviente.

Despues elija el alcance de cobertura:

- **Focalizado** cuando nombran un subsistema, simbolo, maquina de estados, dependencia o duplicacion sospechada: cubra esa frontera completa antes de expandir.
- **Amplio** cuando el pedido cubre el repositorio o pide varios candidatos: particione por dominio de responsabilidad y de cuenta de cada dominio en alcance.

Eliminar una capacidad alcanzable, una interfaz soportada, una representacion almacenada o un camino de compatibilidad es una decision de producto: describa la consecuencia y pida direccion, salvo que el usuario ya la haya elegido.

## Mapa de contratos antes de rankear

El primer borrado plausible no cierra el relevamiento:

1. Lea instrucciones del repo, arquitectura y decision records, manifiestos, guia de tests y convenciones de archivos generados.
2. Inspeccione el estado de control de versiones y preserve el trabajo ajeno. Identifique superficies vendor, generadas, de migracion, fixtures y paquetes publicos antes de clasificar.
3. Trace el camino de runtime desde los entrypoints por configuracion, registro, dispatch, persistencia, procesos y fronteras de red. Registre contratos publicos, dinamicos, persistidos, generados y sensibles a compatibilidad.
4. En modo Change, descubra los comandos de verificacion reales del repositorio y capture un baseline proporcional cuando sea posible; un baseline con fallos acota lo que los checks finales pueden probar.

El mapa de contratos esta completo cuando cada entrypoint y frontera de autoridad en alcance esta enumerado, cada uno traceado lo bastante para nombrar a su dueno y contrato observable, y toda superficie no inspeccionada o externamente indistinguible queda registrada como punto ciego.

## Lista de preservacion explicita

No se tocan como limpieza incidental:

- Autorizacion y validacion de entrada en fronteras de confianza.
- Prevencion de perdida de datos y aislamiento de seguridad.
- Compatibilidad del formato almacenado y del comportamiento en el wire.
- Contratos ya consumidos: codigo externo, plugins, datos persistidos, clientes existentes.
- Esenciales de accesibilidad y la limpieza que establece quiescencia.

Cambiar estas protecciones es un objetivo propio que requiere autorizacion explicita, nunca un efecto lateral de una simplificacion.

## Registro de prueba por candidato

```text
Candidato: contrato, representacion o capa exacta a remover o fusionar
Carga: conceptos, sincronizacion, publicacion o costo de test que crea
Alcanzabilidad: consumidores de produccion, no-produccion, dinamicos, externos y persistidos
Razon: por que existe y si esa razon sigue vigente
Corte: declaraciones, implementaciones, ramas, artefactos, docs y dependencias afectadas
Consecuencia: capacidad o compatibilidad observable que se entrega
Confianza / riesgo: fuerza de la evidencia, incertidumbre, radio de explosion, reversibilidad
Prueba: el check minimo que expondria un corte incorrecto
Efecto neto: conceptos de mantenimiento removidos menos maquinaria de reemplazo agregada
```

Pruebe las fronteras del corte por debajo de la granularidad de archivo cuando el candidato comparte un artefacto con consumidores sobrevivientes. Clasifique cada lead como rankeado, rechazado o no resuelto, y en los no resueltos nombre el hecho que falta para decidirlos.

Conserve o degrade el candidato cuando existe un consumidor real, la alcanzabilidad dinamica sigue sin resolver, una decision vigente aun conserva un dueno que responde por esa arquitectura, el cambio solo reubica complejidad, queda fuera de alcance o no retira una obligacion significativa. Rankee confianza separada del beneficio: una conjetura de alto valor no supera un corte chico y probado.

## Entrega

- **Survey:** reporte cobertura, registros de prueba rankeados, leads rechazados que ensenan o identifican un hecho concreto que falta, y el proximo hecho necesario por cada incertidumbre. El reporte es el producto; no aplique cambios.
- **Change:** elija el corte autorizado mas fuerte, una frontera de ownership por tanda, y valide en anillos amplios dejando un comprobante de operacion: procedimiento en `references/execution-and-recovery.md`.

Para cobertura amplia o arquitectura dinamica, construya el mapa de cobertura y la escalera de evidencia con `references/investigation.md`.

Adaptado de [tt-a1i/archify](https://github.com/tt-a1i/archify) (MIT); ver `NOTICE.md`.

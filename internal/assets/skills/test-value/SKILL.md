---
name: test-value
description: "Auditar el valor de las pruebas y decidir conservar, reforzar, eliminar o convertir tests. Use cuando hay pruebas lentas, flaky o duplicadas, al implementar con tests, al revisar un diff de tests o al diagnosticar un fallo de prueba. (tests, cobertura, flaky, valor de pruebas)"
---

# Valor de las Pruebas

## Core Rule

**Las cuentas de tests, el porcentaje de cobertura y las corridas verdes son evidencia, no juicio. Proteja el resultado que cada prueba defiende, con costo proporcional a su riesgo.**

## Modos de autoridad (elija uno antes de tocar nada)

| Modo | Cuando aplica | Que puede hacer |
|---|---|---|
| Auditoria | Le piden revisar pruebas existentes | Solo lectura: informe con hallazgos, costo y evidencia. Sin cambios |
| Implementacion | Escribe o cambia codigo con sus tests | Agregar, adaptar, reusar o eliminar tests del area afectada |
| Diagnostico | Un test falla | Solo fallos: distinguir regresion, asercion obsoleta, fallo de entorno o test inestable. Mantenga angosto el arreglo pedido |

Un pedido de auditoria es de lectura; un pedido de optimizacion permite cambios acotados a ese alcance. Revisar tests antes de un commit no autoriza a commitear ni a pushear.

## Base de correccion independiente

La implementacion actual y su propia salida no prueban que la expectativa sea correcta. Explique que debe seguir siendo verdad usando requisitos del usuario, contratos publicos, compatibilidad prometida o un fallo real observado.

Para cada test que agrega o cambia, responda tres preguntas en el resumen del cambio:

1. Que error concreto hace fallar este test y que perdida le causa a un usuario o mantenedor.
2. Un refactor equivalente o un resultado valido mejor tambien lo haria fallar. Cual restriccion es realmente contractual y cual es un detalle de implementacion.
3. Que check existente (otro test, type check, lint, integracion en CI) ya atrapa ese mismo error. La proteccion extra justifica su costo de ejecucion y mantenimiento.

Prefiera salida observable, estado, integridad de datos y comportamiento ante fallos. Tests de funciones privadas, snapshots y checks estaticos tambien pueden proteger fronteras reales; su forma sola no define su valor.

## Tabla de decision

| Evidencia | Decision |
|---|---|
| Frontera de fallo valiosa sin cobertura | Reforzar: regresion en la capa mas barata que la exponga; conserve un camino de integracion real donde haga falta |
| Un test existente ya falla por ese error | Convertir en asercion existente: reuselo o extiendalo; no fabrique una familia de fixtures paralela |
| El test congela implementacion no contractual o salida automatica | Eliminar la asercion rigida y asertar propiedades del resultado, tolerancias justificadas o fronteras |
| Varios tests protegen el mismo fallo por el mismo camino | Eliminar duplicados y nombrar la proteccion que sobrevive |
| Un test costoso protege un riesgo distinto | Conservar: mejore fixtures o seleccione ejecucion por riesgo |
| Contrato historico terminado o capacidad removida | Eliminar despues de buscar consumidores restantes |
| No queda claro quien responde por la proteccion o la expectativa | Conservar y nombrar la evidencia que falta; no elimine solo para reducir fallos |

Agregar un test por cada edicion no es el objetivo: cambios de copia y ediciones mecanicas ya cubiertas no necesitan test nuevo. Cuando el usuario autoriza quitar una restriccion del producto, actualice los tests tambien; una asercion vieja no veta un cambio de producto aprobado. Los skips masivos, retries, tolerancias mas anchas o snapshots regenerados no deben ocultar regresiones.

## Modo de falla que motiva esta skill

**Cuando el mismo agente (o la misma persona, en la misma sesion) escribe la implementacion y sus tests, verifique si ambos comparten el mismo supuesto equivocado.** Un suite verde puede validar dos veces la misma expectativa equivocada. Rompa el circulo con un oraculo independiente: ejemplo de usuario, fixture de compatibilidad o calculo externo. Copiar el algoritmo de produccion para generar el valor esperado no es un oraculo.

## Capacidad de discriminar, sin crear otra suite

- Fix de bug: reproduzca el fallo original con la regresion cuando sea practico; si no puede, declare el hueco.
- Asercion relajada: pruebe un caso valido nuevo (debe pasar) y el resultado malo original (debe fallar). Inyeccion temporal de fallas ayuda en errores de consecuencia.
- Consolidar o eliminar: siga los caminos de llamada reales; nombres parecidos, helpers compartidos o cobertura de lineas solapada no prueban duplicacion.
- Fixtures compartidos: reinicie estado mutable; ninguna ganancia puede depender del orden de los tests ni de caches accidentales.

Probes destructivos solo en copias temporales o fixtures controlados, preservando los cambios del usuario.

## Costo de retroalimentacion

- Lea los comandos de test reales del proyecto, las reglas de seleccion de CI y el diff actual antes de elegir el conjunto minimo de checks.
- Confirme que los tests pensados realmente se ejecutaron (filtros, coleccion, skips): un exit 0 sin tests relevantes no es evidencia. Cero seleccion puede ser correcto, pero por razon declarada, no por el codigo verde.
- Reuse resultados solo si revision, entradas, entorno y cobertura siguen aplicando; declare lo reusado.
- Velocidad solo con mediciones comparables; distinga tiempo de caso, de archivo, camino critico y computo total.

## Reporte y fin

Reporte breve: comportamiento protegido, cambios de tests y razon, evidencia ejecutada o reusada, skips y tradeoffs de cobertura intencionales. En auditoria, cierre con candidatos cambiados, conservados o pendientes de evidencia; una ronda termina cuando los de alto valor estan resueltos y el resto no tiene evidencia o cuesta mas de lo que ahorra. Ni borrado interminable ni proceso en crecimiento.

Adaptado de [tt-a1i/archify](https://github.com/tt-a1i/archify) (MIT); ver `NOTICE.md`.
- `references/audit.md`: mapeo de costo, grupos de responsabilidad y seleccion por riesgo para auditorias.
- `references/decision-examples.md`: trampas comunes: snapshots, matrices compartidas, aserciones de fuente, esperas inestables, test doubles.

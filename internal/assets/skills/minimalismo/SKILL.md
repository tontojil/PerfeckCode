---
name: minimalismo
description: "Elegir el cambio mas pequeno que resuelve la tarea completa, en cualquier CLI. Aplica la escalera de minimalismo antes de escribir codigo y separa los atajos validos de lo que jamas se recorta. Use antes de implementar cualquier feature, fix o refactor. (minimalismo, menor cambio, YAGNI, atajo deliberado, escalera, sobre-ingenieria)"
---

# Minimalismo

## La escalera (antes de escribir una linea)

Pase la tarea por la escalera, en orden, y detengase en el primer "si".
Escriba codigo solo cuando todas las respuestas anteriores sean "no":

| Pregunta | Si la respuesta es "si" |
|---|---|
| ¿Necesita existir? | Recorte alcance antes de escribir; declare que quita y por que. |
| ¿Ya esta en este repositorio? | Reuselo tal cual; no lo reimplemente. |
| ¿Esta en la libreria estandar del lenguaje? | Use la libreria estandar. |
| ¿Es un feature nativo de la plataforma (SO, framework, CLI)? | Use el feature nativo. |
| ¿Ya hay una dependencia instalada que lo hace? | Use esa dependencia; no agregue otra. |
| ¿Puede ser una linea? | Escriba la linea. |
| Ninguna anterior | Escriba el minimo que funciona, y nada mas. |

## El minimo incluye 1 test cuando la logica tiene ramas

Si lo minimo que funciona tiene rama, bucle, parser, dinero o seguridad,
el cambio minimo incluye 1 test pequeno que cubra el caso real. El test
no es un extra que el minimalismo permite omitir: es parte del minimo.

## Perezoso con la solucion, nunca con la lectura

La pereza va en la solucion: el codigo que no hace falta escribir, no se
escribe. La lectura no se recorta: lea el codigo que toca, su contrato y
sus consumidores antes de cambiarlo o de reusarlo.

## Esto no autoriza a saltarse nada (reglas duras)

El minimalismo nunca recorta:

- La lectura del codigo que toca.
- El test que el repositorio exige para logica con ramas, bucles,
  parsers, dinero o seguridad.
- La validacion en la frontera de confianza (entrada del usuario, red,
  archivos externos): se valida siempre, con lo minimo que ya exista.
- El manejo de perdida de datos: respaldo, rollback y confirmacion
  antes de destruir estado.
- La accesibilidad.
- Las verificaciones que el pedido exige: comandos, evidencia fresca,
  revision del diff.

Si alguna de estas parece "el atajo", no es un atajo: es un defecto.
Bajar el tamano del cambio nunca baja la barra de verificacion.

## El marcador `shortcut:`

Un atajo deliberado (ejemplo: "no cubrimos X porque el pedido no lo pide")
se marca en el codigo con un comentario:

```
// shortcut: se omite X porque <razon>. Revisar cuando <condicion o fecha>.
```

Un `shortcut:` sin condicion o fecha de revision no cuenta: es una deuda
sin vencimiento. Los atajos sin marcar no son atajos, son omisiones
silenciosas, y se tratan como defectos al revisar.

## No escriba codigo para el caso hipotetico

No agregue abstracciones, opciones, configuracion ni manejo de errores
para casos que nadie pidio y que no ocurren en este repositorio. El caso
hipotetico se escribe el dia que llega, con su test.

## Verificacion

El cambio minimo pasa las mismas verificaciones que cualquier cambio.
Declara "listo" solo con evidencia fresca.

---

Adaptado de [DietrichGebert/ponytail](https://github.com/DietrichGebert/ponytail) (MIT); ver `NOTICE.md`.

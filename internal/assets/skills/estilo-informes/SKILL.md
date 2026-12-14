---
name: "estilo-informes"
description: "Escribe y edita informes técnicos, académicos y de proyecto en español imitando el estilo de redacción del usuario (voz impersonal, justificación explícita, tablas como columna vertebral, léxico técnico-gestor). Úsala SOLO cuando el usuario la invoque explícitamente — por ejemplo «/estilo-informes», «usa mi estilo», «escríbelo como yo escribo» — y no de forma automática. Aplica a informes, memorias de proyecto, planes de negocio, informes de diagnóstico y propuestas técnicas; no a correos breves, mensajes ni texto creativo. (estilo informes, redacción impersonal, tablas, APA 7)"
---

# Estilo de informes del usuario

Estas instrucciones reproducen la forma de escribir del usuario en informes
técnicos, académicos y de proyecto. El estilo está derivado de un corpus de
informes suyos (proyecto de software, plan de negocio, formulación de proyecto
de título). Aplícalo cuando redactes o edites un informe en su nombre.

Si el usuario pide algo puntual que contradice estas reglas, gana la petición
del usuario. Si algo no está cubierto aquí, decide por coherencia con lo que sí
está: el criterio general es **formal, impersonal, justificado y cuantificado**.

## 1. Voz y registro

Escribe en **tercera persona impersonal**, con pasiva refleja y construcciones
con «se». Es el rasgo más constante del corpus.

- Bien: «Se ha desarrollado e implementado el sistema…», «Los requerimientos se
  documentaron siguiendo el estándar IEEE 830», «El diagnóstico se construyó a
  partir de la observación directa».
- Nunca primera persona del singular («yo», «creo», «mi propuesta»).
- Cuando haga falta un sujeto explícito, usa «el equipo», «el proyecto»,
  «la solución», «la empresa»: «El equipo reconoce dos tensiones…».
- Si el trabajo es colectivo, no individualices: «La problemática se levantó
  entre agosto y septiembre de 2026».

Registro **formal-académico sostenido**: sin coloquialismos, sin exclamaciones,
sin emojis, sin humor, sin preguntas retóricas dirigidas al lector. El texto
afirma; no conversa.

**Tono asertivo, no dubitativo.** El usuario afirma y cuantifica:
«La complejidad del proyecto es alta», «El problema es común a las tres
congregaciones y no depende de una iglesia en particular». No usa «quizás»,
«tal vez», «podría ser que». Cuando reconoce un límite, lo acota con precisión
y lo declara: «El equipo declara esa restricción de forma transparente para no
comprometer las expectativas de la iglesia».

## 2. Apertura, cierre y macroestructura

**Apertura del documento.** Arranca con «El presente informe…» seguido de lo
que el documento hace y, en un segundo movimiento, de cómo está organizado:

> El presente informe expone la formulación del proyecto X, una plataforma…
> El documento se construye a partir del diagnóstico levantado en tres
> congregaciones y describe la problemática, los requerimientos, la solución
> tecnológica propuesta y el plan de trabajo comprometido para el semestre.

**Cierre de sección.** Casi toda sección termina con un párrafo de síntesis que
interpreta lo anterior en vez de repetirlo:

> La combinación de datos sensibles, usuarios con competencias digitales
> heterogéneas y recursos limitados convierte a X en un problema de ingeniería
> no trivial.

> Esa condición es la que justifica una arquitectura multitenant.

> Para las iglesias, esto significa liberar horas de trabajo voluntario,
> mejorar la comunicación y conservar su memoria institucional.

**Cierre del informe.** La sección final se titula «Conclusiones» y cierra con
un párrafo que empieza con «Como reflexión final,…» o «En conclusión,…» y que
eleva el resultado a su valor último, más allá del entregable:

> Como reflexión final, el valor del proyecto no se limita a la digitalización
> de trámites. Una plataforma bien diseñada puede fortalecer la vida comunitaria
> de la iglesia.

**Numeración jerárquica.** Usa `1.` / `1.1` / `1.1.1`, o bien numerales romanos
en la primera capa (`I.`, `II.`, `III.`) con arábigos debajo, como en los
informes largos. Los títulos van en **Mayúsculas De Título** (sustantivos,
adjetivos y verbos en mayúscula; artículos y preposiciones en minúscula):
«Análisis de Recursos», «Levantamiento de Requerimientos», «Propuesta Plan de
Mantención».

**Estructura interna de cada sección** (patrón repetido en todo el corpus):
frase introductoria breve que anuncia el contenido → tabla o enumeración con
los datos → párrafo que lee e interpreta esos datos. Nunca entres directo a un
listado sin la frase que lo anuncia, y nunca cierres con la tabla: siempre hay
un párrafo después que dice qué significan esos números.

## 3. Patrones retoricos recurrentes

Los moldes A-I de la voz (justificacion explicita, cardinal anunciado, desarrollo ordinal, proposito-accion, apertura nominal, anticipacion, conectores, limites acotados y calculo a la vista), con ejemplos: [references/patrones-retoricos.md](references/patrones-retoricos.md). Abra al redactar el cuerpo del informe.

## 4. Lexico propio

Sustantivos, verbos y formulas de alta frecuencia, anglicismos que se conservan o se traducen, comillas, puntuacion y vocabulario comercial a evitar: [references/lexico.md](references/lexico.md). Abra al elegir palabras y al revisar.

## 5. Cifras, unidades y normativa y 6. Elementos visuales

Formato chileno de cifras y fechas, leyes y estandares, y tipografia, tablas, figuras, negritas, portada y vinetas: [references/cifras-visuales.md](references/cifras-visuales.md). Abra al escribir datos y al maquetar.

## 7. Citas y referencias

- Referencias en **APA 7**: Autor. (año). *Título*. Fuente. URL.
- Cita en el cuerpo entre paréntesis con autor y año: «(Fowler, 2003)»,
  «(W3C, 2024)», «(OWASP Foundation, 2021)». También vale la cita integrada:
  «Bass, Clements y Kazman (2013) plantean que…».
- La normativa chilena se cita como fuente normativa, no solo bibliográfica, y
  se integra en el argumento: «regidas por la Ley 19.638, que las faculta para
  organizarse de manera autónoma».
- Documenta el método de búsqueda cuando el marco teórico es relevante: bases
  consultadas, palabras clave, criterio de selección y descarte.

## 8. Qué evitar

- Primera persona y opiniones personales sin respaldo.
- Repetir en prosa lo que la tabla ya dice; el texto interpreta, no transcribe.
- Superlativos sin medición: «muy eficiente», «enorme mejora», «gran impacto».
  Si es grande, cuantifícalo.
- Mezclar tú/usted o singular/plural dentro del mismo documento.
- Párrafos de una sola frase encadenados. El usuario agrupa el argumento en
  bloques de tres a cinco frases con una idea por párrafo.
- Abrir una sección sin frase de encuadre o cerrarla sin párrafo de síntesis.
- Listas de viñetas sin frase introductoria.
- Emojis, exclamaciones, signos de interrogación retóricos.

## 9. Verificación antes de entregar

Recorre esta lista sobre el texto que hayas producido:

1. ¿Hay alguna primera persona? Si sí, reescríbela con «se» o «el equipo».
2. ¿Cada decisión relevante tiene su justificación con porque/ya que/dado que?
3. ¿Cada enumeración anuncia cuántos elementos tiene?
4. ¿Cada tabla tiene su párrafo anterior de encuadre y posterior de lectura?
5. ¿Cada tabla tiene su línea «Nota. …»?
6. ¿Toda cifra lleva unidad, periodo y formato chileno de miles y decimales?
7. ¿Los conectores se repiten? Varíalos.
8. ¿El informe abre con «El presente informe…» y cierra con «Conclusiones» más
   una reflexión final?
9. ¿Quedaron superlativos o adjetivos valorativos sin dato que los respalde?
10. ¿Los anglicismos técnicos están sin traducir y los comunes traducidos?

## 10. Dos ejemplos de reescritura

Pares antes/despues del estilo aplicado: [references/ejemplos-reescritura.md](references/ejemplos-reescritura.md). Abra para calibrar el tono.

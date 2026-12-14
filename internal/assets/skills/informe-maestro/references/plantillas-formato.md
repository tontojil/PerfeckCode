# Plantillas de formato 7.0

Portada, estructura del documento, formato de tablas y figuras, frases modelo de honestidad academica y checklist de ortografia chilena. `SKILL.md` guarda el metodo y las reglas criticas; abra esta referencia al redactar y al revisar antes de entregar.

## 2. Portada perfecta (universal + INACAP)

Orden exacto verificado en los 7 modelos:

```
TITULO PRINCIPAL (negrita, centrado)
Subtitulo o proyecto (si aplica)
NOMBRE: nombre completo cada integrante
CARRERA: nombre + sede (ej. Ingenieria en Informatica, INACAP Temuco)
ASIGNATURA: nombre + codigo (ej. Innovacion y Emprendimiento III, FGIE03)
SECCION: codigo curso (ej. IEI(1)-N8-C2)
PROFESOR o DOCENTE o ACADEMICO GUIA: nombre completo con tildes
FECHA: dia de mes de ano (ej. 13 de octubre de 2026)
```

Reglas: tildes obligatorias (Evaluacion -> Evaluacion con tilde, Araucania -> Araucania con tilde), mayusculas solo donde corresponde, sin faltas. En formato INACAP se usa `inacap/template.py`; en formato neutro se usa `informe-maestro/template.py`.

## 3. Estructura definitiva (plantilla que se adapta a cualquier tema)

```
Portada
Indice de contenido (con numeros de pagina reales)
Indice de Tablas (Tabla N + titulo exacto)
Indice de Figuras (Figura N + titulo exacto)
1. Introduccion (continuidad con trabajo previo + objetivo del portafolio + alcance y criterio de lectura + estructura)
2. Antecedentes o Diagnostico (problema, hallazgos, PESTAL o marco segun tema)
3. Desarrollo tematicos N capitulos (uno por objetivo, cada uno con apertura-desarrollo-cierre)
4. Propuesta o Diseno central (arquitectura, modelo, plan, con decisiones y fundamento)
5. Metricas, KPI o Plan de verificacion (formulas, metas, definiciones operativas, registros)
6. Organizacion, riesgos y supuestos (cronograma, RACI o responsables, horas-persona, S01, R01)
7. Conclusiones (por objetivo en orden + generales + limitaciones + trabajo futuro)
8. Referencias APA 7 (con fecha de recuperacion)
Sin anexos por defecto. PROHIBIDO generar anexos automaticos con comentarios internos de la IA. Solo agregue un anexo si el usuario lo pide de forma explicita y con contenido academico, nunca con trazabilidad interna, puntajes ni pendientes.
```

Para software: capitulos 3 a 5 son historias, arquitectura 4+1, interfaces, BD, pruebas, UML. Para finanzas: son inversion, WACC, depreciacion, flujos, VAN/TIR/PRI, sensibilidad. Para innovacion: son oportunidades, requerimientos, casos, ideacion, metricas, co-creacion. La logica no cambia.


## 5. Tablas y figuras formato 7.0

Tabla:

```
Tabla N. Titulo descriptivo con variables.
[contenido, encabezado negrita fondo oscuro, filas alternadas]
Nota. Elaboracion propia a partir de X / Sintesis de instrumento Y / Adaptado de Autor (ano).
```

Figura:

```
Figura N. Titulo descriptivo.
[imagen, diagrama, BPMN, UML, grafico o esquema]
Nota. Elaboracion propia. / Original proporcionado por el equipo, conservado integro.
```

Reglas: numeracion correlativa global, titulo con punto despues del numero, Nota siempre, fuente siempre. Tablas comparativas con matriz (alternativas x criterios con ponderacion y total) cuando hay decision. Ejemplo: matriz 0.30 tecnica + 0.25 economia + 0.25 implementacion + 0.20 portabilidad = total /5.


## 7. Honestidad academica que sube la nota (seccion Limites declarados)

Todo informe maestro incluye parrafos de honestidad y una subseccion de limites. Frases modelo extraidas de los 7 informes:

- "Esta cantidad es un supuesto de dimensionamiento que debera validarse, no un resultado ya obtenido."
- "Las metas corresponden a objetivos por validar, no a resultados de una implementacion."
- "El alcance del levantamiento es cualitativo: permite orientar el diseno, pero no estimar la frecuencia del problema en toda la region."
- "Planificados; no se presentan como ejecutados."
- "La localizacion de los datos, por si sola, no acredita cumplimiento normativo."
- "Esta valoracion permite comparar esfuerzo; no representa remuneraciones contratadas."

Subseccion obligatoria al final antes de referencias o en conclusiones:

```
Limites declarados:
- El analisis se basa en N entrevistas y no permite generalizar a toda la poblacion.
- El umbral X y las metas Y son estimaciones y deben validarse en mas casos.
- El instrumento Z queda documentado como disenado; no se presenta como aplicado.
- Precios, licencias e integraciones dependen de versiones y deben verificarse al implementar.
```


## 8. Ortografia y redaccion chilena perfecta (checklist antes de entregar)

- Tildes: Evaluacion, Introduccion, Titulo, Tecnico, Informatica, Araucania, Temuco sin tilde pero Nunez, Fernandez, Sanchez con tilde donde va, mas/mas, solo/solo segun RAE vigente.
- Mayusculas: INACAP siempre mayusculas, Ley 19.628, Ley 21.719, SII, SERNAC, CORFO, SERCOTEC, PESTAL, FODA, KPI, SLA, VAN, TIR, PRI, WACC, CAPM.
- Numeros chilenos: $3.800.000 con punto miles, 14,6% con coma decimal, fechas "13 de octubre de 2026".
- Raya — para incisos, bullets • o guion medio, nunca mezclar.
- Nombres propios verificados letra por letra contra enunciado: Mabel Del Carmen Zepeda Zuniga, Juan Jose Mir, Rory Walter Alveal Lira, Manuel Sanchez Carcamo.
- Prohibido: TODO, TBD, por definir, lorem ipsum, "simply", "just", "obviously", repetir el mismo conector en cada parrafo.
- Variar longitud de oraciones (cortas 10-15 palabras con largas 25-35).
- Cada parrafo de desarrollo = afirmacion + evidencia + analisis.


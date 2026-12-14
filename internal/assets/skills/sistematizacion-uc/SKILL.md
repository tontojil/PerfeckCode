---
name: sistematizacion-uc
description: Sistematizacion UC Trabajo Social en centro personas mayores, plan de accion e informe licenciatura. Parametrizable por autor Jara/Martinic/Cifuentes, formato UC APA 7. (UC, sistematizacion, personas mayores, plan accion)
---

# Sistematizacion UC — Trabajo Social Personas Mayores v1

Genera Informe Plan de Accion (12-15 p.) y Propuesta Sistematizacion (8-10 p.) con formato UC, no INACAP.

## Filosofia

1. **Pauta docente UC > todo**
2. **Contenido investigado con voz de personas mayores, no inventado**
3. **Formato UC** (esta skill): azul UC `#003366`, dorado `#C9A86A`, Times 12 o Calibri 11, interlineado 1.5, margenes 2.54 cm, APA 7

## CONFIG_AUTORA (completar antes de redactar)

```text
CONFIG_AUTORA = {
  universidad: "Pontificia Universidad Catolica de Chile / Escuela de Trabajo Social",
  grado: "Licenciada en Trabajo Social / en proceso de titulacion",
  centro: "[Nombre] / Comuna / 30-90 participantes 60+",
  enfoque_teorico: "critico | sistemico | fenomenologico",
  rol_autora: "practicante | coordinadora",
  autor_sistematizacion: "Jara | Martinic | Cifuentes",
  periodo: "AAAA-MM a AAAA-MM (minimo 4 meses)",
  eje: "1 frase. Ej: Acompanamiento social y participacion: tension proteccion vs autonomia"
}
```

Regla: cambio de una variable = reescritura de objetivo + pregunta eje + tabla categorias. No mezclar autores en capitulo interpretativo.

## Flujo 6 fases (16-18 semanas)

F0 Propuesta (sem 1-2): delimitacion, objeto, objetivos, eje, metodo segun autor, cronograma, etica
F1 Diagnostico participativo (sem 2-5): ficha, mapa actores, arbol problemas, FODA, diario 01-04
F2 Priorizacion y Plan (sem 5-6): matriz gravedad/frecuencia/factibilidad/interes, marco logico, Gantt 8-12 sem, RACI, linea base
F3 Ejecucion y monitoreo (sem 7-12): bitacora semanal, plan A vs B, monitoreo sem 9
F4 Sistematizacion (sem 12-15): linea tiempo validada, interpretacion segun autor, reflexion epistemologica + etica UC, 5-7 lecciones
F5 Devolucion y cierre (sem 16-18): jornada 60-90 min lenguaje claro, folleto 2 p., acta firmada >=60% asistentes

## Ruta segun autor

| Autor | Elegir si | Capitulo que genera |
|---|---|---|
| Jara 5 tiempos | Facilitadora, aprendizajes transformadores | Recuperacion historica + interpretacion critica + puntos llegada |
| Martinic CIDE | Investigadora/gestora, eficacia | Hipotesis accion, consistencia teoria-practica |
| Cifuentes | Foco identidad TS | Categorias disciplinares, horizonte transformacion |
| Transversal | Todas | Aylwin-Toledo UC (ciclo operativo) + Schon (diario reflexivo) |

Categorias por enfoque:
critico: autonomia-decision, participacion-incidencia, edadismo institucional
sistemico: red familiar, rol equipo, derivacion efectiva
fenomenologico: sentido permanencia, habitar, cuerpo-tiempo

## Referencias de la skill

- [references/indices-normativa-instrumentos.md](references/indices-normativa-instrumentos.md) — indices listos de ambos documentos, marco normativo para el Capitulo 1, instrumentos I1-I6 y metricas XLSX. Abra al planificar fases y al redactar capitulos y datos.
- [references/workflow-docx.md](references/workflow-docx.md) — uso de `template_uc.py`, API y ejemplo minimo. Abra al generar el DOCX.
- [references/referencias-y-anexo-hegemonia.md](references/referencias-y-anexo-hegemonia.md) — fuentes APA 7 verificadas 2026 y anexo Freire-Gramsci-Vivero Arriagada (matriz F0-F5 y protocolo x10). Abra al armar el marco referencial y las citas.

## Formato UC (diferencia INACAP)

- Portada: escudo UC superior, "Pontificia Universidad Catolica de Chile / Facultad de Ciencias Sociales / Escuela de Trabajo Social", titulo, autora, docente guia, centro, ciudad-mes-ano. Franja inferior azul `#003366` + linea dorada `#C9A86A`. NUNCA rojo INACAP `#ed1c24`
- Cuerpo: Times 12 o Calibri 11 (una sola), interlineado 1.5, margenes 2.54 cm, paginacion inferior derecha desde Introduccion
- Tablas/figuras APA 7 numeradas con nota fuente. Lenguaje: personas mayores
- Citas: Jara, O. (2018); Cifuentes, R. M. (2019); Martinic, S. (1998); Aylwin, N. et al. (1976); Schon, D. (1983)


## Gate calidad (bloqueante)

QC-01 paradigma unico + QC-05 plan trazable H->A + QC-06 afirmacion+evidencia + QC-07 5+ citas PM-01 + QC-09 descripcion+interpretacion+tension + QC-13 consentimiento+anonimato + QC-18 aporte vs cita + QC-19 similitud <15%. Rubrica 100 pts: epistemologia 20 + rigor 20 + voz mayores 20 + plan 15 + etica 10 + APA 15.

## Reglas CRITICAS

1. Pauta docente UC > esta skill. Si contradice, seguir docente.
2. NUNCA inventar datos, citas, testimonios. Cada afirmacion = evidencia + codigo (DC-01, PA-02, BT-03, AP-04).
3. NUNCA fotos frontales ni RUT/direccion/RSH nominales en cuerpo. Codigos PM-01.
4. NUNCA lenguaje edadista (abuelitos, viejitos, carga). Usar personas mayores, titulares de derechos.
5. SIEMPRE devolucion con acta firmada. Sin devolucion no hay sistematizacion UC.
6. SIEMPRE espanol neutro, habla normal y neutra.


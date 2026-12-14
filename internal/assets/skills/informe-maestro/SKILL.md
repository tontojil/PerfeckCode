---
name: informe-maestro
description: Sistema definitivo para informes de cualquier tema con maxima calificacion, densidad verificable, tablas y figuras numeradas, formulas justificadas, limites declarados, APA 7 y DOCX. (informes, reportes, tesis, diagnostico, diseno)
---

# Informe Maestro v3 — Sistema Definitivo para Maxima Calificacion

Sintesis de 7 informes modelo con nota maxima: Diente Feliz (124p, 59 tablas, 35 figuras, 26058 palabras, indice con puntos y numeros reales), CientoUno Titulo (57p, 42 tablas, 16 figuras), EVA2 Pymes Araucania (30p, 21 tablas, 8 figuras), EVA1 Portafolio (PESTAL, vaciado, categorizacion), GreenIoT Financiero (20 tablas, VAN/TIR/WACC), Andina PowerBI (gobierno datos DAMA), Rory GreenIoT (sensibilidad).

## 0. Formato y extension universal perfecta (cualquier tema, cualquier largo)

Usted define esto ANTES de redactar, nunca despues. Vale para tesis, diagnostico, software, BI, finanzas, innovacion, sistematizacion y titulo:

- Formato: INACAP con `inacap/template.py` si hay carrera o asignatura INACAP. Neutro con `informe-maestro/template.py` solo si el usuario pide neutro u otra institucion. PROHIBIDO crudo: siempre `heading`, `body`, `table` o `tabla_maestra`, `figure` o `figura_pie` y `cierre`.
- Extension REAL en Word con margen +2: nunca entregue justo. Si piden 80, entregue 82 a 84 reales en Word. Minimos no negociables por tipo: parrafo body 90 a 110 palabras, tabla 6 a 8 filas mas titulo `Tabla N. Titulo.` y `Fuente:` con Nota, figura con `Figura N. Titulo.` y Nota, cierre 100% de capitulos.
- QA estricto de extension antes de declarar listo: corra script que imprima promedio de palabras por parrafo body y maximo. Exija promedio mayor a 85 y ningun body largo por debajo de 70. Exija 6 a 8 filas por tabla con 3+ palabras por celda. Si promedio da 42 como fallo Informe40, reescriba a 95 reales. Luego verifique paginas REALES en Word hasta pedidas +2.
- Verificacion REAL en loop con imagenes: cada figura con imagen de 14 cm vale 0.50 paginas, cada tabla de 7 filas vale 0.35, cada parrafo de 100 palabras vale 0.22. Total real = palabras / 450 + tablas x 0.35 + figuras_con_imagen x 0.50 + 6. Si piden 80 con 10 figuras, planifique 13000 palabras + 120 tablas + 10 figuras = 28.9 + 42.0 + 5.0 + 6 = 81.9. Figura sin imagen NO cuenta espacio: use siempre `image(doc, path, width_cm=14, description, number)` con PNG existente, centrado y pie `Figura N. Titulo.` mas Nota 9pt. Verifique que cada PNG abre y que el Indice de Figuras calza. Si Word muestra 78 para 80, agregue 800 palabras + 4 tablas + 2 figuras.


## Referencias de la skill

El metodo, el flujo y las reglas criticas viven aqui; el detalle de formato, metricas y generacion vive en `references/`:

- [references/plantillas-formato.md](references/plantillas-formato.md) — portada, estructura del documento, tablas y figuras, frases de honestidad y checklist de ortografia. Abra al redactar y antes de entregar.
- [references/rubrica-y-metricas.md](references/rubrica-y-metricas.md) — minimos de densidad y rubrica 100 puntos. Abra al planificar la extension y al autoevaluar.
- [references/formulas-ejemplo.md](references/formulas-ejemplo.md) — formula con parametros, fuentes y calculo aplicado (Ke, WACC, VAN, TIR, PRI, KPI). Abra al escribir cifras.
- [references/workflow-docx.md](references/workflow-docx.md) — formato neutro vs INACAP, codigo con `template.py`, reconstruccion de indices y repositorios. Abra al generar el DOCX.

## 4. Sistema de codigos de trazabilidad (solo interno, nunca en DOCX)

Los codigos D1-Dn, F1-Fn, CU, RF, CA, K, S01 y R01 son solo apuntes internos de la IA en el chat. PROHIBIDO escribirlos en el DOCX, en tablas visibles o en anexos. Si necesita verificar cobertura, informe en el chat en 1 parrafo, sin tablas de trazabilidad ni matriz contra rubrica en el documento.

PROHIBIDO incluir en el DOCX las 3 tablas internas: (a) objetivos vs capitulos, (b) trazabilidad completa, (c) informe vs rubrica. Esos comentarios de la IA van solo en el chat si el usuario los pide, nunca en el documento entregado.


## 9. Anexos (solo si el usuario los pide)

PROHIBIDO generar anexos automaticos. No agregue Anexo A, B, C ni D por defecto, y nunca incluya catalogos codificados, matrices de trazabilidad ni comentarios internos de la IA. Si el usuario pide un anexo academico de forma explicita, incluya solo ese contenido y citelo una vez en el cuerpo.

## 10. Flujo de trabajo en 7 pasos (no se salta ninguno)

1. Intake minimo en 1 mensaje: tema, tipo, audiencia, extension, portada completa, rubrica, insumos previos.
2. Propuesta de indice completo numerado antes de redactar. Sin indice aprobado no hay redaccion.
3. Investigacion: minimo 3 queries WebSearch, 5 fuentes (1 norma, 1 academica, 1 dato, 1 marco, 1 alternativa), WebFetch a cada URL el dia de entrega.
4. Escritura por capitulos con patron apertura-desarrollo-cierre. Cada capitulo con al menos 1 tabla. Conteo continuo de tablas, figuras, palabras.
5. Cobertura: verifique en el chat que cada objetivo quedo cubierto, sin escribir codigos ni tablas de trazabilidad en el DOCX.
6. Honestidad: agregue limites declarados y metas marcadas por validar. Supuestos y riesgos van redactados en prosa, sin codigos S01 ni R01 visibles en el documento.
7. QA y entrega: checklist ortografia, conteo real paginas/tablas/figuras/referencias, skill verificacion-final. El puntaje, la ruta y los pendientes del estudiante se informan solo en el chat, nunca dentro del DOCX.


## 13. Diferencial 7.0 vs IA generica (por que Claude y Gemini se veian mejor)

Los informes flojos de 9 a 11 paginas con 11 a 15 tablas fallan en lo mismo. Usted corrige asi:

- Extension real desde el inicio: planifica con palabras / 450 + tablas x 0.33 + 6 y expande hasta superar lo pedido con margen de 2 paginas, nunca justo.
- Cierres 100%: cada capitulo abre con proposito y cierra conectando al siguiente. Diente Feliz tiene 14 cierres. Sin cierre el capitulo queda suelto y baja a 5.0.
- Tablas que deciden: al menos una matriz comparativa con ponderacion cuando hay decision (ejemplo 0.30 tecnica + 0.25 economia + 0.25 implementacion + 0.20 portabilidad). Las tablas descriptivas solas son de 6.0.
- Figuras con Nota siempre y citadas en cuerpo. 15 figuras con pie "Figura N. Titulo." mas Nota. Sin figura el informe es solo texto.
- Codigos en tablas tambien cuentan: D, F, CU, RF, RNF, CP, HU, S, R y N viven dentro de celdas. El conteo debe sumar parrafos mas celdas, no solo parrafos.
- PDF grandes sin FaaS: NUNCA use Read en PDF de 30 a 124 paginas porque falla con `PDF parser FaaS call failed`. Use `pypdf` en local para contar paginas, tablas, figuras y palabras del modelo.

## Reglas CRITICAS

- NUNCA inventar datos, entrevistas, cifras, citas ni URLs. Lo no validado es Supuesto S01.
- NUNCA numero sin formula, parametro y fuente. NUNCA meta presentada como resultado.
- SIEMPRE indice aprobado antes de redactar, patron apertura-cierre por capitulo y limites declarados. PROHIBIDO tablas de trazabilidad y matriz contra rubrica dentro del DOCX.
- SIEMPRE conteo real: paginas, tablas, figuras, palabras, referencias. Ruta completa + numeros solo en el chat, nunca en el documento.
- WebFetch a cada URL el dia de entrega. Si no abre, se elimina.

## Archivos

```
~/.claude/skills/informe-maestro/
├── SKILL.md
└── template.py
```

Espejo identico en `skills/informe-maestro/`.

---

---
name: inacap
description: Generar documentos académicos formato INACAP en DOCX, informes, evaluaciones, portada y trabajos universitarios. (DOCX, academic, document, python-docx)
---

# INACAP Academic Document Generator — v4

Genera documentos DOCX con formato institucional INACAP.

## Filosofia

3 pilares:

1. **Instrucciones del profesor > todo**
2. **Contenido investigado, no inventado**
3. **Formato institucional INACAP** (esta skill)

---

## Flujo de trabajo

### Paso 1: Recolectar datos

Preguntar (si no estan en el contexto):

| Dato | Ejemplo |
|---|---|
| Carrera | `"Ingenieria en Informatica"` |
| Asignatura | `"Aseguramiento de Calidad"` |
| Titulo | `"Analisis de Calidad ISO 25010 — Zoom"` |
| Subtitulo (opcional) | `""` |
| Profesor | `"Roberto Conejeros Gomez"` |
| Integrantes | `["Persona 1", "Persona 2"]` |
| Fecha | `"Mayo 2026"` |
| Sede | `"INACAP Santiago Centro"` |
| Instrucciones del profesor | pegar texto, adjuntar PDF, o describir |

### Paso 2: Analizar instrucciones

Extraer: secciones exigidas, extension, tipo de informe, metodo de citacion, rubrica.

### Paso 3: Investigar

WebSearch con al menos 3 queries. 5+ fuentes verificables.

### Paso 4: Escribir contenido

Lenguaje formal tercera persona. Cada parrafo: afirmacion + evidencia + analisis.

### Paso 5: Generar DOCX

Script Python que importa de `template.py`.

### Paso 6: Auto-evaluar

Contra rubrica del profesor. Si < 80%, corregir.

---

## Referencias de la skill

El cuerpo de `SKILL.md` guarda el flujo, las reglas criticas y la postura; el detalle vive en `references/`, dentro del directorio de esta skill:

- [references/formato-docx.md](references/formato-docx.md) — especificaciones exactas de pagina, colores institucionales, tipografia, portada, header, footer y tablas. Abra antes de generar o revisar el DOCX.
- [references/workflow-docx.md](references/workflow-docx.md) — patron de uso de `template.py`, API completa, tabla de contenido, imagenes, citas APA en codigo, assets y repositorios. Abra al escribir el script de generacion.
- [references/redaccion-detectores-ia.md](references/redaccion-detectores-ia.md) — tecnicas que reducen falsos positivos, que nunca hacer, defensa ante un cuestionamiento de autoria. Abra si el informe pasa por detector de IA o se cuestiona la autoria.
- [references/anexo-7.0.md](references/anexo-7.0.md) — sistema A-I para maxima calificacion: portada verificada, densidad, trazabilidad, plantillas por carrera, honestidad, ortografia chilena, checklist pre-generacion y prohibiciones. Aplique en todo trabajo INACAP sin excepcion.

## Citacion APA

Default: APA 7ma Edicion. Si el profesor pide otra cosa, seguir al profesor.

**Cita en texto**: `(Apellido, Ano)` para 1 autor, `(Apellido y Apellido, Ano)` para 2, `(Apellido et al., Ano)` para 3+.

---


## Reglas CRITICAS

### Formato
1. **Tipografia**: SIEMPRE Arial. Calibri PROHIBIDO.
2. **Colores**: NUNCA azul. Solo rojo `#ed1c24`, negro `#231f20`, grises, blanco.
3. **Body**: 11pt justificado (regla institucional v4).
4. **H1**: 14pt bold `#231f20` + borde inferior rojo `#ed1c24`.
5. **H2**: 12pt bold `#ed1c24` (rojo INACAP).
6. **Header logo**: 8.31 cm ancho (tamano exacto de referencia).
7. **Footer borde**: `#BFBFBF` gris, NO rojo ni negro.
8. **Footer texto**: `#666666` gris, NO negro.
9. **Tabla header bg**: `#231f20` negro corporativo, NO azul.
10. **Tabla filas alternadas**: `#E7E6E6` gris, NO celeste.
11. **Portada**: sin labels ("Profesor:", "Integrantes:"). Solo valores centrados.
12. **Interlineado**: 1.0 sencillo para todo.
13. **Parrafos consecutivos**: espacio visible (6pt space_after).

### Contenido
- NUNCA inventar datos, estadisticas, o citas.
- NUNCA texto placeholder o lorem ipsum.
- SIEMPRE investigar con WebSearch antes de escribir.
- SIEMPRE lenguaje formal academico tercera persona.
- CADA parrafo de desarrollo = afirmacion + evidencia + analisis.

### Instrucciones del profesor
- Prioridad ABSOLUTA sobre esta skill.
- Si el profesor contradice algo aca → seguir al profesor.
- Siempre preguntar por instrucciones si no fueron proporcionadas.

---

## Archivos de la skill

```
~/.claude/skills/inacap/
├── SKILL.md              # Este archivo
├── template.py           # Generador DOCX (python-docx)
└── assets/
    ├── inacap_logo.png       # Logo header (982×131 px)
    └── cover_banner_wide.png # Banner portada (2550×700 px)
```

**Compatibilidad:** la ruta canónica es `~/.claude/skills/inacap` y no debe cambiarse. En OpenCode esta skill se descubre y resuelve de forma nativa, sin copiarla; el proyecto la refleja en `skills/inacap/` solo como espejo idéntico.

---


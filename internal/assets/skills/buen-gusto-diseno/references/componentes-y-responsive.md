# Reglas de componentes y responsive

Detalle por tipo de elemento y por viewport que `SKILL.md` resume. Consulte estas reglas al describir componentes y al definir el comportamiento responsive del `DESIGN.md`.

### 6. Define Layout Principles
- No overlapping elements — every element occupies its own clear spatial zone. No absolute-positioned content stacking
- Centered Hero sections are BANNED when variance exceeds 4 — force Split Screen, Left-Aligned, or Asymmetric Whitespace
- The generic "3 equal cards horizontally" feature row is BANNED — use 2-column Zig-Zag, asymmetric grid, or horizontal scroll
- CSS Grid over Flexbox math — never use `calc()` percentage hacks
- Contain layouts using max-width constraints (e.g., 1400px centered)
- Full-height sections must use `min-h-[100dvh]` — never `h-screen` (iOS Safari catastrophic jump)

### 7. Define Responsive Rules


### 8. Encode Motion Philosophy
- **Spring Physics default:** `stiffness: 100, damping: 20` — premium, weighty feel. No linear easing
- **Perpetual Micro-Interactions:** Every active component should have an infinite loop state (Pulse, Typewriter, Float, Shimmer)
- **Staggered Orchestration:** Never mount lists instantly — use cascade delays for waterfall reveals
- **Performance:** Animate exclusively via `transform` and `opacity`. Never animate `top`, `left`, `width`, `height`. Grain/noise filters on fixed pseudo-elements only

### 9. List Anti-Patterns (AI Tells)
Encode these as explicit "NEVER DO" rules in the DESIGN.md:
- No emojis anywhere

## Referencias

- [references/design-md-template.md](references/design-md-template.md) — plantilla completa de `DESIGN.md`, que debe codificar cada seccion y practicas de escritura. Abra al redactar el archivo de salida.
- [references/ejemplo-clinica-dental.md](references/ejemplo-clinica-dental.md) — ejemplo minimo real copiable (reserva de horas, clinica dental), con las referencias Material 3 y Apple HIG aplicadas. Abra como base antes de escribir el suyo.
- [references/anexo-referencias-checklist.md](references/anexo-referencias-checklist.md) — fuentes oficiales, repositorios verificables y checklist final. Abra al validar el `DESIGN.md` antes de entregarlo.


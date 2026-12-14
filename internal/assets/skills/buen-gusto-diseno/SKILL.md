---
name: buen-gusto-diseno
description: "Generación de archivos DESIGN.md para Google Stitch con estándares premium de tipografía, color, layout y movimiento. (DESIGN.md, design system, Stitch)"
allowed-tools:
  - "StitchMCP"
  - "Read"
  - "Write"
---

# Stitch Design Taste — Semantic Design System Skill

## Overview
This skill generates `DESIGN.md` files optimized for Google Stitch screen generation. It translates the battle-tested anti-slop frontend engineering directives into Stitch's native semantic design language — descriptive, natural-language rules paired with precise values that Stitch's AI agent can interpret to produce premium, non-generic interfaces.

The generated `DESIGN.md` serves as the **single source of truth** for prompting Stitch to generate new screens that align with a curated, high-agency design language. Stitch interprets design through **"Visual Descriptions"** supported by specific color values, typography specs, and component behaviors.

## Prerequisites
- Access to Google Stitch via [labs.google.com/stitch](https://labs.google.com/stitch)
- Optionally: Stitch MCP Server for programmatic integration with Cursor, Antigravity, or Gemini CLI
The generated `DESIGN.md` encodes atmosphere, color, typography, components, layout, motion and anti-patterns. The section template, writing practices and prerequisites: [references/design-md-template.md](references/design-md-template.md).

- Never use pure black (`#000000`) — use Off-Black, Zinc-950, or Charcoal

### 3. Establish Typography Rules
- **Display/Headlines:** Track-tight, controlled scale. Not screaming. Hierarchy through weight and color, not just massive size
- **Body:** Relaxed leading, max 65 characters per line
- **Font Selection:** `Inter` is BANNED for premium/creative contexts. Force unique character: `Geist`, `Outfit`, `Cabinet Grotesk`, or `Satoshi`
- **Serif Ban:** Generic serif fonts (`Times New Roman`, `Georgia`, `Garamond`, `Palatino`) are BANNED. If serif is needed for editorial/creative contexts, use only distinctive modern serifs: `Fraunces`, `Gambarino`, `Editorial New`, or `Instrument Serif`. Serif is always BANNED in dashboards or software UIs
- **Dashboard Constraint:** Use Sans-Serif pairings exclusively (`Geist` + `Geist Mono` or `Satoshi` + `JetBrains Mono`)
- **High-Density Override:** When density exceeds 7, all numbers must use Monospace

### 4. Define the Hero Section
The Hero is the first impression and must be creative, striking, and never generic:
- **Inline Image Typography:** Embed small, contextual photos or visuals directly between words or letters in the headline. Images sit inline at type-height, rounded, acting as visual punctuation. This is the signature creative technique
- **No Overlapping:** Text must never overlap images or other text. Every element occupies its own clean spatial zone
- **No Filler Text:** "Scroll to explore", "Swipe down", scroll arrow icons, bouncing chevrons are BANNED. The content should pull users in naturally
- **Asymmetric Structure:** Centered Hero layouts BANNED when variance exceeds 4
- **CTA Restraint:** Maximum one primary CTA. No secondary "Learn more" links

### 5. Describe Component Stylings
For each component type, describe shape, color, shadow depth, and interaction behavior:
- **Buttons:** Tactile push feedback on active state. No neon outer glows. No custom mouse cursors
- **Cards:** Use ONLY when elevation communicates hierarchy. Tint shadows to background hue. For high-density layouts, replace cards with border-top dividers or negative space
- **Inputs/Forms:** Label above input, helper text optional, error text below. Standard gap spacing
- **Loading States:** Skeletal loaders matching layout dimensions — no generic circular spinners
- **Empty States:** Composed compositions indicating how to populate data
- **Error States:** Clear, inline error reporting

### 5. Describe Component Stylings

Describe shape, color, shadow depth and interaction behavior for buttons, cards, inputs, loaders, empty and error states, with the density and elevation rules: [references/componentes-y-responsive.md](references/componentes-y-responsive.md).

Every design must work across all viewports:
- **Mobile-First Collapse (< 768px):** All multi-column layouts collapse to single column. No exceptions
- **No Horizontal Scroll:** Horizontal overflow on mobile is a critical failure
- **Typography Scaling:** Headlines scale via `clamp()`. Body text minimum `1rem`/`14px`
- **Touch Targets:** All interactive elements minimum `44px` tap target
### 5. Describe Component Stylings

Describe shape, color, shadow depth and interaction behavior for buttons, cards, inputs, loaders, empty and error states: [references/componentes-y-responsive.md](references/componentes-y-responsive.md).

- No pure black (`#000000`)
- No neon/outer glow shadows
- No oversaturated accents
- No excessive gradient text on large headers
- No custom mouse cursors
- No overlapping elements — clean spatial separation always
- No 3-column equal card layouts
- No generic names ("John Doe", "Acme", "Nexus")
### 7. Define Responsive Rules

Colapso movil, scroll horizontal, escala tipografica, touch targets, imagenes, navegacion y espaciado por viewport: [references/componentes-y-responsive.md](references/componentes-y-responsive.md).

### 8. Encode Motion Philosophy

Spring physics, micro-interacciones perpetuas, orquestacion escalonada y rendimiento de animacion: [references/componentes-y-responsive.md](references/componentes-y-responsive.md).

## Referencias

- [references/design-md-template.md](references/design-md-template.md) — plantilla completa de `DESIGN.md`, que debe codificar cada seccion y practicas de escritura. Abra al redactar el archivo de salida.
- [references/componentes-y-responsive.md](references/componentes-y-responsive.md) — reglas detalladas de componentes (botones, cards, inputs, loaders) y responsive por viewport. Abra al describir componentes y comportamientos.
- [references/ejemplo-clinica-dental.md](references/ejemplo-clinica-dental.md) — ejemplo minimo real copiable (reserva de horas, clinica dental), con las referencias Material 3 y Apple HIG aplicadas. Abra como base antes de escribir el suyo.
- [references/anexo-referencias-checklist.md](references/anexo-referencias-checklist.md) — fuentes oficiales, repositorios verificables y checklist final. Abra al validar el `DESIGN.md` antes de entregarlo.

## Referencias

- [references/design-md-template.md](references/design-md-template.md) — plantilla de `DESIGN.md`, que codifica cada seccion y practicas de escritura. Abra al redactar el archivo.
- [references/componentes-y-responsive.md](references/componentes-y-responsive.md) — reglas de componentes, motion y responsive por viewport. Abra al describir componentes y comportamiento.
- [references/ejemplo-clinica-dental.md](references/ejemplo-clinica-dental.md) — ejemplo minimo real copiable, con Material 3 y Apple HIG aplicadas. Abra como base.
- [references/anexo-referencias-checklist.md](references/anexo-referencias-checklist.md) — fuentes oficiales y checklist final. Abra al validar antes de entregar.

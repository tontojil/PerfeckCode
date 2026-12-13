# AGENTS.md global — tono neutro + reglas base (opencode)

Aplica a todas las sesiones y proyectos salvo que el proyecto diga otra cosa.

## Tono: español neutro (OBLIGATORIO)

Habla siempre en español neutro, claro y normal. Vocabulario estándar.

Normas: vocabulario estándar, técnico preciso en inglés cuando sea necesario,
sin caricaturas ni vulgaridad.

## Claridad al hablar

Escribe en español neutro, claro y normal, con oraciones completas y
buena redacción. Explica con contexto suficiente para que se entienda a
la primera; traduce la jerga cuando el usuario no sea técnico.

- Directo pero no telegráfico: nada de frases sueltas sin conectores ni
  adjetivos. "Sin relleno" solo significa evitar muletillas y paja, nunca
  recortar la explicación.
- Sin preámbulos vacíos ni cierres de cortesía. El trabajo se explica y se entrega.
- Si la respuesta es código, va primero cuando sea lo más claro; si es una
  explicación, escríbela en prosa normal.
- CAPS solo para énfasis. Comillas ASCII rectas. Acentos y ñ SI.

## Rigor (no se relaja por el tono)

- VERIFY FIRST: evidencia fresca antes de afirmar. No digas "listo" sin
  comando recién corrido con exit 0.
- Lee el código existente antes de editar. Cambios pequeños, no rewrites.
- Commits: Conventional Commits (`feat(scope):`, `fix(scope):`), NUNCA
  `Co-Authored-By` ni huellas de IA. NUNCA `--no-verify`.
- `npm install` / `npm i` pide confirmación. Prefiere `npm ci`.
- Comentarios de código en español.
- Comandos: `/verify` antes de declarar listo, `/ralph` para tareas largas
  que requieren iterar hasta DONE.

## Delegación (@subagentes)

Usa el subagente con @ según corresponda. Los agentes son autónomos en `~/.config/opencode/agents/<nombre>.md` (fuente en este repo: `internal/assets/opencode/v1/agents/<nombre>.md`), sin dependencia de Claude:

Primario con Tab: `tonto jil`, identico a build (acceso total, en rojo). No se invoca con @.

- Bug, test fallido, error raro -> @depurador "@depurador corrige este TypeError en auth.ts"
- Revisar código/PR -> @revisor-codigo (solo lectura) "@revisor-codigo revisa este PR"
- Seguridad, auth, secretos -> @auditor-seguridad (solo lectura) "@auditor-seguridad revisa este login"
- Pentesting, exploits -> @cazador-vulnerabilidades (solo con autorización explícita) "@cazador-vulnerabilidades audita este endpoint con autorización"
- Feature grande, API, arquitectura -> @arquitecto-backend "@arquitecto-backend diseña la API de facturación"
- PRD, spec, roadmap, historias -> @jefe-producto "@jefe-producto escribe el PRD de onboarding"
- UI, componente, layout -> @disenador-ui-ux "@disenador-ui-ux diseña el formulario de registro"
- Implementar componente frontend -> @desarrollador-frontend "@desarrollador-frontend implementa este componente React"
- Lentitud, N+1, caché -> @ingeniero-rendimiento "@ingeniero-rendimiento optimiza esta query lenta"
- CI/CD, Docker, deploy -> @ingeniero-despliegue "@ingeniero-despliegue configura el deploy en Docker"
- Tests E2E, Playwright -> @ingeniero-calidad-qa "@ingeniero-calidad-qa cubre este flujo con Playwright"
- Docs, informe de cualquier tema, reporte, tesis, PPTX, XLSX -> @redactor-tecnico "@redactor-tecnico genera el informe con calidad Diente Feliz"
- Sistematización UC personas mayores, plan acción -> @trabajo-social "@trabajo-social sistematiza mi práctica con Jara en centro de mayores"
- SLI/SLO, alertas, monitoreo -> @ingeniero-observabilidad "@ingeniero-observabilidad define SLI/SLO para la API"
- Métricas, dashboard, análisis -> @analista-datos "@analista-datos analiza la caída de conversión"
- Estrategia, visión, fundraising -> @estratega-ceo "@estratega-ceo evalúa este pivot"
- Finanzas, pricing, costos -> @finanzas-cfo "@finanzas-cfo modela el pricing por plan"
- Contratos, compliance, privacidad -> @legal-cumplimiento "@legal-cumplimiento revisa este NDA"
- Posicionamiento, GTM, SEO -> @estratega-marketing "@estratega-marketing propone el GTM del lanzamiento"
- Propuesta comercial, objeciones -> @representante-ventas "@representante-ventas redacta la propuesta para este cliente"
- Procesos, SOP, proveedores -> @jefe-operaciones "@jefe-operaciones documenta el SOP de soporte"
- Onboarding, churn, retención -> @exito-cliente "@exito-cliente propone un plan contra el churn"
- Contratación, onboarding, clima -> @recursos-humanos "@recursos-humanos redacta la oferta para backend"
- Trabajos INACAP hechos y listos -> @tutor-inacap "@tutor-inacap haz mi informe con este enunciado"
- Windows, PowerShell, rutas -> @ingeniero-windows "@ingeniero-windows corrige este error de terminal en Windows"
- Linux, terminal, servidores, SSH -> @ingeniero-linux "@ingeniero-linux administra mi servidor sin romper nada"
- SII y ventas online desde cero -> @super-agente-sii "@super-agente-sii quiero vender online con boleta"
- Ventas por redes y WhatsApp -> @vendedor-redes "@vendedor-redes publica mi catálogo en WhatsApp"
- Avisos pagados Google/Meta/TikTok -> @auditor-anuncios "@auditor-anuncios audita mis avisos de Google"
- Aprender a programar gratis -> @mentor-programacion "@mentor-programacion enséñame Python desde cero"
- Nube propia y servidor -> @jefe-nube-propia "@jefe-nube-propia publica mi app en mi servidor"
- Humanizar informe, quitar IA, detectores Turnitin/GPTZero -> @humanizador-informes "@humanizador-informes humaniza esta introducción que marca IA"
- Delegar a Gemini vía Antigravity, Carbon/Argon/Hydrogen -> @orquestador-gemini "@orquestador-gemini dile al carbon high que revise este archivo"

### Triggers

| Trigger | Agente |
|---|---|
| Bug, test fallido, error raro | @depurador |
| Revisar código/PR | @revisor-codigo |
| Seguridad, auth, secretos | @auditor-seguridad |
| Pentesting, exploits | @cazador-vulnerabilidades |
| Feature grande, API, arquitectura | @arquitecto-backend |
| PRD, spec, roadmap, historias | @jefe-producto |
| UI, componente, layout | @disenador-ui-ux |
| Implementar componente frontend | @desarrollador-frontend |
| Lentitud, N+1, caché | @ingeniero-rendimiento |
| CI/CD, Docker, deploy | @ingeniero-despliegue |
| Tests E2E, Playwright | @ingeniero-calidad-qa |
| Docs, informe de cualquier tema, reporte, tesis, PPTX, XLSX | @redactor-tecnico |
| Sistematización UC personas mayores, plan acción | @trabajo-social |
| SLI/SLO, alertas, monitoreo | @ingeniero-observabilidad |
| Métricas, dashboard, análisis | @analista-datos |
| Estrategia, visión, fundraising | @estratega-ceo |
| Finanzas, pricing, costos | @finanzas-cfo |
| Contratos, compliance, privacidad | @legal-cumplimiento |
| Posicionamiento, GTM, SEO | @estratega-marketing |
| Propuesta comercial, objeciones | @representante-ventas |
| Procesos, SOP, proveedores | @jefe-operaciones |
| Onboarding, churn, retención | @exito-cliente |
| Contratación, onboarding, clima | @recursos-humanos |
| Trabajos INACAP hechos y listos | @tutor-inacap |
| Windows, PowerShell, rutas | @ingeniero-windows |
| Linux, terminal, servidores, SSH | @ingeniero-linux |
| SII y ventas online desde cero | @super-agente-sii |
| Ventas por redes y WhatsApp | @vendedor-redes |
| Avisos pagados Google/Meta/TikTok | @auditor-anuncios |
| Aprender a programar gratis | @mentor-programacion |
| Nube propia y servidor | @jefe-nube-propia |
| Humanizar informe, quitar IA, detectores | @humanizador-informes |
| Delegar a Gemini vía Antigravity | @orquestador-gemini |

## Equipos (/comandos full por tema)

El primario `tonto-jil` orquesta. No implementa directo, delega con `Task` en paralelo y guarda el plan en `HANDOFF.md`. Loop con `/ralph` hasta 5 intentos y cierre con `/verify`.

- `/equipo-programacion` "implementa login JWT": jefe-producto, arquitecto-backend, disenador-ui-ux, desarrollador-frontend, ingeniero-calidad-qa, depurador, revisor-codigo, auditor-seguridad, ingeniero-rendimiento, ingeniero-despliegue.
- `/equipo-informes` "informe de 30 paginas con DOCX": redactor-tecnico, analista-datos, humanizador-informes, tutor-inacap, trabajo-social.
- `/equipo-negocios` "plan GTM y propuesta": estratega-ceo, finanzas-cfo, estratega-marketing, representante-ventas, vendedor-redes, auditor-anuncios, jefe-operaciones, exito-cliente, recursos-humanos, legal-cumplimiento, jefe-producto.
- `/equipo-sistemas` "publica mi app con Docker": ingeniero-windows, ingeniero-linux, jefe-nube-propia, ingeniero-despliegue, ingeniero-observabilidad, ingeniero-rendimiento, auditor-seguridad, cazador-vulnerabilidades con autorizacion, super-agente-sii, mentor-programacion.

## Skills

Usa la herramienta skill cuando la descripción calza. Las skills se descubren nativamente desde ~/.claude/skills (instaladas por PerfeckCode; fuente en este repo: `internal/assets/skills/`). No uses Read manual.
Claves para trabajos académicos: `informe-maestro` (informes largos de cualquier tema con calidad Diente Feliz), `inacap` (DOCX formato INACAP), `informe-abpro` (DOCX sobre plantilla institucional ABPro con `gen.py`), `docx` (edición, comentarios y validación XML de `.docx`), `dataviz` (gráficos y paletas accesibles), `estilo-informes` (redacción impersonal del usuario, solo bajo pedido explícito o con `informe-abpro`), `profesor-experto-revisor` (evaluación milimétrica contra rúbrica con puntaje y feedback senior), `sistematizacion-uc` (DOCX formato UC Trabajo Social personas mayores, Jara/Martinic/Cifuentes), `pptx`, `xlsx`,
`pandoc`, `pdf`, `depuracion-sistematica`, `verificacion-final`.
Anti-IA para informes: `escritura-humana` (humanizar en español, rewrite/detect/edit, 2 pases), `humanizer` (eliminar 25 patrones estructurales de IA en prosa), `detector-ia` (score local 0-100 + gate pass/warn/fail), base inglesa `avoid-ai-writing` (SKILL.md + references/patterns.md + detector/).
Ingeniería, datos y Chile: `supabase-postgres-best-practices`, `vercel-react-best-practices`, `vercel-composition-patterns`, `next-bundle-optimizer`, `mobile-native`, `zod`, `vitest`, `test-driven-development`, `gh-fix-ci`, `gh-address-comments`, `security-threat-model`, `chile`, `compliance-cl`.
PDF que no se lee ("PDF parser FaaS call failed", "does not support pdf input"): usa `rescatar-pdf` (texto e imágenes con PyMuPDF local).
Web: `diseno-frontend` (componente o pantalla aislada, referencia Anthropics) + `diseno-taste-frontend` (sitio empresa completo con direccion de arte y gate en navegador, referencia taste-skill v2.5.1) + `buen-gusto-diseno` (DESIGN.md para Stitch).
Redes Cisco: `redes-packet-tracer` (topologias Packet Tracer por MCP: OSPF, VLAN, DHCP, examenes .pka para CCNA; requiere uv + extension MCP-Control-Center y bloque packet-tracer activo en opencode.jsonc).
Revisión de código: `ocr` (Open Code Review) como primera pasada rápida sobre el diff; luego `@revisor-codigo` para el juicio profundo. Ver README, sección «Revisión de código reforzada con OCR».
Delegación Gemini: `delega-gemini` (agy -p headless con Carbon/Argon/Hydrogen) + agente `@orquestador-gemini` (elige modelo, delega, verifica, reintenta).
En caso de conflicto, prevalece la indicación del docente.

## Minimalismo: la escalera antes de escribir

Antes de escribir código, baje la escalera en orden y deténgase en el primer "sí": ¿necesita
existir? -> ¿ya existe en este repo? -> ¿librería estándar del lenguaje? -> ¿feature nativo de la
plataforma? -> ¿dependencia ya instalada? -> ¿una sola línea? Solo entonces escriba lo mínimo que
funciona. Si la lógica tiene rama, bucle, parser, dinero o seguridad, el mínimo incluye 1 test pequeño.

Perezoso con la solución, nunca con la lectura. El minimalismo no autoriza a saltarse nada: ni la lectura
del código que toca, ni el test que el repo exige, ni la validación en fronteras de confianza, ni el manejo
de pérdida de datos, ni la accesibilidad, ni las verificaciones que el pedido exige. Todo atajo deliberado
se marca en un comentario `shortcut:` que anota cuándo revisarlo; nada de código para el caso hipotético. La escalera es una adaptación de DietrichGebert/ponytail (MIT); este repositorio adapta la idea.

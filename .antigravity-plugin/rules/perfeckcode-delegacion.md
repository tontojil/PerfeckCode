---
trigger: always_on
---

# Delegación y skills — PerfeckCode para Antigravity

Las definiciones de agentes viven en ~/.gemini/config/agents/<nombre>.md y las skills en ~/.gemini/config/skills/<nombre>/SKILL.md. Active el agente por nombre según la tabla; cargue la skill leyendo su SKILL.md cuando la tarea calce.


## Delegación (agentes por nombre)

Active el agente indicado por su nombre, con un prompt completo. El catálogo
activo vive en `~/.gemini/config/agents/<nombre>.md`.

- Bug, test fallido, error raro -> `depurador` "corrija este TypeError en auth.ts"
- Revisar código/PR -> `revisor-codigo` (solo lectura) "revise este PR"
- Seguridad, auth, secretos -> `auditor-seguridad` (solo lectura) "revise este login"
- Pentesting, exploits -> `cazador-vulnerabilidades` (solo con autorización explícita) "audite este endpoint con autorización"
- Feature grande, API, arquitectura -> `arquitecto-backend` "diseñe la API de facturación"
- PRD, spec, roadmap, historias -> `jefe-producto` "escriba el PRD de onboarding"
- UI, componente, layout -> `disenador-ui-ux` "diseñe el formulario de registro"
- Implementar componente frontend -> `desarrollador-frontend` "implemente este componente React"
- Lentitud, N+1, cache -> `ingeniero-rendimiento` "optimice esta query lenta"
- CI/CD, Docker, deploy -> `ingeniero-despliegue` "configure el deploy en Docker"
- Tests E2E, Playwright -> `ingeniero-calidad-qa` "cubra este flujo con Playwright"
- Docs, informe INACAP, PPTX, XLSX -> `redactor-tecnico` "genere el informe INACAP"
- Sistematización UC personas mayores, plan acción -> `trabajo-social` "sistematice mi práctica con Jara en centro de mayores"
- SLI/SLO, alertas, monitoreo -> `ingeniero-observabilidad` "defina SLI/SLO para la API"
- Métricas, dashboard, análisis -> `analista-datos` "analice la caída de conversión"
- Estrategia, visión, fundraising -> `estratega-ceo` "evalúe este pivote"
- Finanzas, pricing, costos -> `finanzas-cfo` "modele el pricing por plan"
- Contratos, compliance, privacidad -> `legal-cumplimiento` "revise este NDA"
- Posicionamiento, GTM, SEO -> `estratega-marketing` "proponga el GTM del lanzamiento"
- Propuesta comercial, objeciones -> `representante-ventas` "redacte la propuesta para este cliente"
- Procesos, SOP, proveedores -> `jefe-operaciones` "documente el SOP de soporte"
- Onboarding, churn, retención -> `exito-cliente` "proponga un plan contra el churn"
- Contratación, onboarding, clima -> `recursos-humanos` "redacte la oferta para backend"
- Trabajos INACAP hechos y listos -> `tutor-inacap` "haga mi informe con este enunciado"
- Windows, PowerShell, rutas -> `ingeniero-windows` "corrija este error de terminal en Windows"
- Linux, terminal, servidores, SSH -> `ingeniero-linux` "administre mi servidor sin romper nada"
- SII y ventas online desde cero -> `super-agente-sii` "quiero vender online con boleta"
- Ventas por redes y WhatsApp -> `vendedor-redes` "publique mi catálogo en WhatsApp"
- Avisos pagados Google/Meta/TikTok -> `auditor-anuncios` "audite mis avisos de Google"
- Aprender a programar gratis -> `mentor-programacion` "enséñeme Python desde cero"
- Nube propia y servidor -> `jefe-nube-propia` "publique mi app en mi servidor"
- Delegar a Gemini vía Antigravity, Carbon/Argon/Hydrogen -> `orquestador-gemini` "dile al carbon high que revise este archivo"

Coherencia de rol: `arquitecto-backend` y `disenador-ui-ux` diseñan;
`jefe-producto` define producto; `revisor-codigo`, `auditor-seguridad` y
`cazador-vulnerabilidades` son solo lectura. No implementan código. Perfeck
implementa el backend inline y delega el frontend en `desarrollador-frontend`.

## Ruteo proporcional

Resuelva inline la tarea pequeña y entendida, sin invocar subagentes. Delegue solo si cumple alguna condición: exploración mayor a 3 llamadas, 2 o más unidades independientes con superficies disjuntas, sesión larga que exige dividir el trabajo, o riesgo alto que exige verificador independiente. El tamaño o la cantidad de archivos nunca decide el ruteo.

## Puertas de clarificación y humanas

Si el alcance, los criterios de aceptación o la superficie de edición son
ambiguos, pregunte antes de actuar. No haga push, merge, deploy, publicación
ni release sin confirmación explícita. El commit queda en manos del usuario.

## Revisión por riesgo

Califique el riesgo antes de revisar. En riesgo alto (datos, seguridad, auth, secretos, contratos compartidos, concurrencia, delivery sin test) exija verificador independiente y revisión 4R acotada al diff. En riesgo medio aplique una pasada focalizada. En riesgo bajo basta lectura estructural. Congele el candidato con `git diff` antes de revisar.

## Test-first

Por cada regla nueva escriba 1 test en rojo antes de implementarla. Por cada comando existente agregue 1 test de regresión que cubra su comportamiento. Si no existe test runnable, explique la excepción y corra checks funcionales equivalentes antes de declarar listo.

## RDD

Trabaje por estados visibles: Working cuando aún cambia, Checking cuando ejecuta prueba funcional y revisión acotada, Ready cuando el candidato exacto tiene evidencia suficiente, Needs decision cuando solo usted puede decidir alcance, riesgo o delivery. Congele el candidato con `git diff` antes de revisar para que la evidencia pertenezca a esa versión exacta. La revisión es proporcional al riesgo y el commit queda siempre en sus manos.

## Skills

Cargue la skill con la herramienta `skill` por su id cuando la tarea calce.
Consulte skill-registry.md como referencia. Si falta una skill en el registro
y vive en `~/.claude/skills/<nombre>/SKILL.md`, léala con Read.

- Trabajos académicos: skill `inacap` (DOCX formato INACAP), skill `informe-abpro` (DOCX sobre plantilla institucional ABPro con `gen.py`), skill `docx` (edición, comentarios y validación XML de `.docx`), skill `estilo-informes` (redacción impersonal del usuario, solo bajo pedido explícito o con `informe-abpro`), skill `profesor-experto-revisor` (revisión exhaustiva contra rúbrica con puntaje y feedback senior), skill `sistematizacion-uc` (DOCX formato UC Trabajo Social personas mayores, Jara/Martinic/Cifuentes), skill `pptx`, skill `xlsx`, skill `pandoc`, skill `pdf`, skill `dataviz`.
- Anti-IA para informes: skill `escritura-humana`, skill `humanizer`, skill `detector-ia`, skill `avoid-ai-writing`.
- Verificación, testing y GitHub: skill `verificacion-final`, skill `depuracion-sistematica`, skill `vitest`, skill `test-driven-development`, skill `gh-fix-ci`, skill `gh-address-comments`, skill `security-threat-model`.
- Web, diseño y datos: skill `diseno-frontend`, skill `diseno-taste-frontend`, skill `buen-gusto-diseno`, skill `vercel-react-best-practices`, skill `vercel-composition-patterns`, skill `next-bundle-optimizer`, skill `mobile-native`, skill `zod`, skill `supabase-postgres-best-practices`.
- Marco Chile: skill `chile` (tributario, laboral, societario), skill `compliance-cl` (Leyes 21.719 y 21.595).
- Redes Cisco: skill `redes-packet-tracer` (topologias Packet Tracer por MCP: OSPF, VLAN, DHCP, examenes .pka para CCNA; requiere uv + extension MCP-Control-Center y bloque packet-tracer activo en opencode.jsonc).
- Revisión de código: `ocr` como primera pasada sobre el diff; luego active el agente `revisor-codigo` para el juicio profundo.
- Delegación Gemini: skill `delega-gemini` (agy -p headless con Carbon/Argon/Hydrogen) + agente `orquestador-gemini`.
- En caso de conflicto, prevalece la indicación del docente.

---
name: api-claude
description: "Referencia de la API de Claude: modelos, precios, streaming, tools y caching. Úsalo cuando programes contra la API; verifica precios y modelos vigentes online porque cambian rápido. (Claude API, models, pricing)"
license: Complete terms in LICENSE.txt
---

# Aplicaciones con Claude API

## Cuando usar (leer primero)

Utilice esta skill cuando programe contra la API de Claude/Anthropic o cuando
pregunte por modelos, precios, limites o caching. Nunca responda de memoria:
lea la referencia del lenguaje que corresponda (`python/`, `typescript/`,
`curl/`, etc.). Los modelos y precios cambian con rapidez. Si la respuesta
afecta costo o un despliegue, verifique en linea antes de afirmar. Si el
proyecto utiliza otro proveedor (OpenAI, Gemini, Ollama), esta skill no aplica.

This skill helps you build LLM-powered applications with Claude. Choose the right surface based on your needs, detect the project language, then read the relevant language-specific documentation.

## Before You Start

Scan the target file (or, if no target file, the prompt and project) for non-Anthropic provider markers - `import openai`, `from openai`, `langchain_openai`, `OpenAI(`, `gpt-4`, `gpt-5`, file names like `agent-openai.py` or `*-generic.py`, or any explicit instruction to keep the code provider-neutral. If you find any, stop and tell the user that this skill produces Claude/Anthropic SDK code; ask whether they want to switch the file to Claude or want a non-Claude implementation. Do not edit a non-Anthropic file with Anthropic SDK calls. (Exception: the `prompt-audit` subcommand is non-interactive and does not stop here - it records non-Anthropic provider markers in its report's stated assumptions and never proposes switching a non-Anthropic file to the Anthropic SDK.)

## Output Requirement

When the user asks you to add, modify, or implement a Claude feature, your code must call Claude through one of:

1. **The official Anthropic SDK** for the project's language (`anthropic`, `@anthropic-ai/sdk`, `com.anthropic.*`, etc.). This is the default whenever a supported SDK exists for the project.
2. **Raw HTTP** (`curl`, `requests`, `fetch`, `httpx`, etc.) - only when the user explicitly asks for cURL/REST/raw HTTP, the project is a shell/cURL project, or the language has no official SDK.

Never mix the two - don't reach for `requests`/`fetch` in a Python or TypeScript project just because it feels lighter. Never fall back to OpenAI-compatible shims.

**Never guess SDK usage.** Function names, class names, namespaces, method signatures, and import paths must come from explicit documentation - either the `{lang}/` files in this skill or the official SDK repositories or documentation links listed in `shared/live-sources.md`. If the binding you need is not explicitly documented in the skill files, WebFetch the relevant SDK repo from `shared/live-sources.md` before writing code. Do not infer Ruby/Java/Go/PHP/C# APIs from cURL shapes or from another language's SDK.

**If WebFetch or repository access fails** (network restricted, timeouts, clone blocked): do not keep retrying - write code from the patterns and namespace/package tables in the `{lang}/` file, run the compiler or interpreter on it, and iterate on the error output. For statically-typed SDKs (C#, Java, Go) a compile-fix loop against local errors reaches working code faster than blocked network research.
## Referencias

Todo el detalle vive en `references/`, una sección por archivo, en el orden
del documento original. Las rutas `{lang}/`, `shared/` y `curl/` citadas
abajo son relativas a la raíz de esta skill.

| Archivo | Leerlo cuando |
|---|---|
| `references/01-referencias-oficiales.md` | Se necesita el enlace a la documentación oficial de Anthropic o a la referencia de la Messages API. |
| `references/02-ejemplo-minimo-probado.md` | Se quiere un ejemplo de arranque verificado en Python, cURL o TypeScript. |
| `references/03-repositorios-pertinentes.md` | Se buscan los SDK oficiales y el cookbook en GitHub. |
| `references/04-defaults-y-deriva-api.md` | Siempre antes de escribir código: modelo por defecto, defaults y los puntos de deriva de la API que invalidan lo aprendido en entrenamiento. |
| `references/05-subcomandos.md` | La petición es un subcomando (`migrate`, `prompt-audit`, `upgrade`, `cost-optimize`): ejecuta la guía indicada sin resumirla. |
| `references/06-deteccion-de-lenguaje.md` | Antes de leer ejemplos de código: detectar el lenguaje del proyecto y su soporte de features. |
| `references/07-eleccion-de-superficie.md` | Elegir entre llamada única, workflow, Tool Runner, Managed Agents o Agent SDK, y decidir si conviene construir un agente. |
| `references/08-arquitectura.md` | Entender `POST /v1/messages` y los endpoints de apoyo. |
| `references/09-modelos-actuales.md` | Tabla de modelos vigentes con precios, regla del modelo por defecto y detalles de Claude Fable 5.1. |
| `references/10-autenticacion.md` | Resolución de credenciales cuando `ANTHROPIC_API_KEY` no está definida. |
| `references/11-thinking-y-esfuerzo.md` | Configurar thinking adaptativo y effort por modelo. |
| `references/12-compactacion.md` | Conversaciones largas cerca del límite de contexto (compaction server-side). |
| `references/13-prompt-caching.md` | Optimizar el caché de prompts: prefijo, breakpoints e invalidadores silenciosos. |
| `references/14-fast-mode.md` | Fast mode en Opus 5/4.8: flags, precios y límites. |
| `references/15-presupuestos-de-tarea.md` | Presupuestos de token para bucles agénticos (`task_budget`). |
| `references/16-clientes-de-proveedor.md` | Cliente dedicado por plataforma: Bedrock (Mantle), Foundry y Vertex AI. |
| `references/17-mensajes-de-sistema-mid-conversacion.md` | Añadir instrucciones de operador sin invalidar el caché del prefijo. |
| `references/18-agentes-gestionados.md` | Surface Managed Agents: agentes persistentes, sesiones y su subcomando de onboarding. |
| `references/19-herramientas-de-servidor.md` | Declarar web search, web fetch, code execution y tool search server-side. |
| `references/20-entrada-de-documentos-y-archivos.md` | PDF base64, Files API y citas. |
| `references/21-patrones-de-tool-use.md` | Strict tool use, llamadas paralelas, Tool Runner y programmatic tool calling. |
| `references/22-otras-superficies-api.md` | Batches, Models API, stop details, Admin API y configuración de cliente. |
| `references/23-federacion-de-identidad.md` | Workload Identity Federation con variables de entorno. |
| `references/24-guia-de-lectura.md` | Mapa de tarea a archivo: qué `{lang}/` y `shared/` leer para cada caso. |
| `references/25-cuando-usar-webfetch.md` | Datos «latest» o coverages no incluidos aquí. |
| `references/26-errores-comunes.md` | Antes de entregar: los pitfalls frecuentes de la API y de los SDK. |

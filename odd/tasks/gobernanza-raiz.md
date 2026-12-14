---
# Gobernanza de la raíz de PerfeckCode

La raíz quedó rota: `AGENTS.md` cataloga el producto instalable en vez de instruir el trabajo en el repo, `.gitattributes` apunta 17 reglas linguist a un `skills/` que no existe, y hay manifiestos de plugin en la raíz que nadie verifica. Esta unidad deja la raíz con la misma gobernanza que gentle-ai: instrucciones para quien trabaja aquí, cada directorio con consumidor real y contratos atados a test.

## Specs

S1. El `AGENTS.md` de la raíz instruye a quien trabaja EN este repositorio (qué es, cómo está partido, dónde vive el contrato de conteos, cómo se verifica), no cataloga los assets instalables. Cita textual: «el agents.md de la raiz no tiene nada que ver con el proyecto de las cosas».

S2. Todo directorio de la raíz debe tener un consumidor real. Cita: «mira los .claudeplugin o cosas asi eso ensucia el proyecto».

S3. Ningún documento repite un conteo que pueda desviarse del contrato sin que un test lo detecte.

S4. Los manifiestos de plugin funcionan de verdad en su CLI o no existen. Cita: «que funcione todo como es correspondido».

S5. Ninguna regla de `.gitattributes` puede apuntar a una ruta inexistente.

## Tasks

T1 — S1 — Reescribir `AGENTS.md` como instrucciones de trabajo en el repo (qué es, layout, contrato de conteos, comandos de verificación, ramas, puntero a `internal/assets/skill-registry.md`); arreglar la enumeración de `claude/rules/common` y el puntero de índice de skills en `CLAUDE.md`; documentar en `CONTRIBUTING.md` la regla `scripts/` (tooling del repo, corrible por cualquiera) vs `.github/scripts/` (conectado solo a CI). (esta unidad)

T2 — S2,S4 — Arreglar los tres manifiestos de plugin de la raíz (ver L2): `.claude-plugin/` funciona; `.antigravity-plugin/` no declara componentes y falla al instalar; `.codex-plugin/` declara un conteo de skills que no coincide con el embed. Cada manifiesto queda operativo en su CLI o se elimina.

T3 — S3,S4 — Test de rutas y conteos de los manifiestos de plugin contra el embed, equivalente a `TestManifestMatchesEmbed`: si un plugin declara componentes o conteos, se verifica; si no se puede verificar, no existe.

T4 — S3 — Quitar los conteos vencidos de los documentos (README.md, `docs/architecture.md`, `CONTRIBUTING.md`) y atar lo que quede al contrato: un conteo en prosa solo se escribe si un test lo detecta cuando se desvía de `contracts/manifest.json`.

T5 — S5 — Reapuntar las reglas linguist de `.gitattributes` de `skills/...` (raíz inexistente) a las rutas reales del embed, verificando cada destino, y agregar `.atl/` y `.codegraph/` a `.gitignore`. (esta unidad)

T6 — S2 — `SECURITY.md`: no existe en la raíz. Crear uno real (canal de reporte, alcance, tiempo de respuesta) o registrar que no aplica.

## Log

L1. Pedido del usuario, textual: mira algo que me dijieron era que perfeckcode quedo muy desordenado porque mira los .claudeplugin o cosas asi eso ensucia el proyecto creo o no ya que no tiene que estar en la raiz y tanbien el agents.md de la raiuz no tiene nada que ver con el proyecto de las cosas entonces quiero que analises eso para que quede con la misma gobernanza que gentle-ai y que sea realmetne un harness programado en go y bien optimizado y que fncione todo como es correspondido.

L2. Auditoría medida: `.claude-plugin` instala de verdad (111 skills, 34 agentes, ~9.330 tokens permanentes), `.antigravity-plugin` falla con `agy plugin install` («failed to copy plugin: The system cannot find the path specified») y no declara componentes, `.codex-plugin` declara 127 skills cuando hay 131 SKILL.md, `.opencodereview/rule.json` lo consume `ci-verify.yml` y su invalidación rompe ese job.

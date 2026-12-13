# Uso previsto de PerfeckCode

## Qué es

Un instalador (binario Go `perfeckcode`) que deja un equipo de agentes especialistas, skills por tarea y reglas de verificación listos en opencode o Claude Code, con una sola fuente de verdad (`internal/assets/`) embebida en el binario.

## Cuándo usar cada perfil

| Perfil | Cuándo |
|---|---|
| V1 (`--version v1`, primario `tonto-jil`) | opencode actual en su versión estable: el uso diario por defecto |
| V2 (`--version v2`, primario `perfeck`) | OpenCode 2.0: permisos nativos (`permissions`), plugins y temas propios. Para migrar una instalación V1 existente con traducción de permisos, use el migrador bun (`internal/assets/claude/scripts/install-opencode.mjs`), no la copia cruda |

## Qué no es

- No es un runtime de agentes: no ejecuta modelos ni orquesta sesiones; solo instala y verifica configuración.
- No gestiona claves API: crea `~/.claude/settings.json` desde la plantilla solo si no existe y nunca lo sobrescribe. Sus claves viven ahí, fuera del repo.
- No pisa trabajo del usuario: todo reemplazo pasa por respaldo `.backup-<fecha>` y `uninstall` es reversible por defecto.

## Ramas

`main` es producción final (punto de restauración); `develop` es donde se desarrolla. Toda PR de feature va a `develop`; a `main` solo llega el merge de release, que además puede disparar el workflow de release con un tag `v*`.

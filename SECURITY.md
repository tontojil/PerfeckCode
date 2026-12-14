# Política de seguridad - PerfeckCode

## Superficie que importa

PerfeckCode es un binario Go que instala agentes, skills, reglas y hooks en los directorios de configuración de sus clientes (Claude Code, Codex, opencode v1/v2, Antigravity). Un defecto en este proyecto tiene impacto real en:

- **Escritura en la configuración del usuario**: `perfeckcode install`, `upgrade` y `uninstall` escriben y reemplazan archivos en `~/.claude`, `~/.codex`, `~/.config/opencode`, `~/.gemini` y en el `PATH` del usuario. Cada reemplazo va precedido de un respaldo (`.backup-*` / `.uninstall-*`).
- **Hooks ejecutables**: el payload embebido (`internal/assets/claude/hooks/`) incluye hooks ejecutables en varios lenguajes (bash, sh, Python) que quedan cableados en `settings.json` y corren en eventos del cliente, con los permisos del usuario.
- **Descarga y verificación de artefactos**: `install.sh`, `install.ps1` y `perfeckcode upgrade` descargan binarios desde GitHub Releases y los reemplazan de forma atómica; ahí vive la cadena de confianza del binario.
- **`settings.json` create-only por diseño**: el instalador nunca sobrescribe un `settings.json` existente; solo `--merge-hooks` (opt-in) añade entradas, con respaldo previo. Cualquier código que escriba ese archivo sin querer es un defecto grave.

## Cómo reportar

Por el canal privado de GitHub: **Security Advisories** de este repositorio (pestaña *Security* → *Report a vulnerability*). No abra un issue público: el detalle de una vulnerabilidad va primero al advisory privado. Ese flujo de GitHub es el único canal de reporte: no hay correo de seguridad ni clave PGP.

## Qué incluir en el reporte

- Comando afectado y versión: salida de `perfeckcode version`.
- Cliente (harness) y sistema operativo.
- Cómo se instaló: binario del release, `install.sh`/`install.ps1`, Homebrew o `--from-source`.
- Reproducción mínima: pasos exactos, entrada y salida observada vs. esperada.

## Alcance y versiones

Solo el **último release publicado** recibe soporte de seguridad. No hay backports ni LTS a versiones anteriores.

## Qué está verificado y qué no

- Los artefactos de release llevan **suma SHA-256** contra `checksums.txt` y una **attestation de build provenance** (estándar SLSA, firmada por GitHub vía OIDC desde el workflow de release).
- El checksum responde "¿el archivo que descargué es el que se publicó?" (integridad). La attestation responde "¿lo produjo el workflow de release de este repositorio?" (procedencia). No responden lo mismo.
- **No están firmados con una clave del proyecto**: no existe firma PGP ni clave propia que verificar.
- El procedimiento de verificación (incluido `gh attestation verify`) está en [docs/instalacion.md](docs/instalacion.md) y [docs/actualizacion.md](docs/actualizacion.md); no se duplica aquí.

## Expectativas

Proyecto personal: la atención de reportes es de mejor esfuerzo, sin SLA ni tiempos comprometidos.

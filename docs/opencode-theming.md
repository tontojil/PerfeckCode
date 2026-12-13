# Contrato de tema de OpenCode v2 — `perfeckcode.json`

Este documento define el contrato de roles semánticos del tema nativo de PerfeckCode para
OpenCode v2. El rol de superficie/texto/borde/estado viene del catálogo semántico de
[`iOfficeAI/AionUi`](https://github.com/iOfficeAI/AionUi) (licencia Apache-2.0), adaptado al
subconjunto de tokens que acepta el esquema de temas de OpenCode v2.1.2.

## Dónde vive

- El tema se envía dentro de `internal/assets/opencode/v2/themes/perfeckcode.json` y se
  distribuye embebido con el binario (el `go:embed` cubre `themes/`; **este documento no es un
  asset instalable**, es documentación del repositorio).
- El contrato de tokens aceptados está fijado en `internal/assets/opencode/v2/tests/theme.test.ts`
  (deriva del `CompleteThemeTokensDefinition` del esquema v2.1.2). Ese test valida que el tema
  declara **todos** los tokens del contrato, sin huecos.

## Regla de oro: las variables desconocidas se descartan en silencio

El host de OpenCode **descarta silenciosamente cualquier clave que el esquema no acepte**. Una
clave mal escrita no produce error ni advertencia: el token simplemente no existe y la UI cae al
valor por defecto del host. Por eso:

- No inventes claves fuera del contrato; si necesitas un rol nuevo, primero verifica que el
  esquema lo acepta y agrégalo al validador del test.
- Los cambios de valores sí son visibles; los cambios de claves no.

## Mapa de roles: catálogo AionUi → tokens OpenCode v2

| Rol (catálogo AionUi)             | Token del tema                          | Valor actual                |
| --------------------------------- | --------------------------------------- | --------------------------- |
| `--bg-base` (superficie primaria) | `background.base`                       | `$hue.neutral.800` (#0a0a0d) |
| `--bg-1` (panel/tarjeta)          | `background.raised.base`                | `$hue.neutral.700` (#141419) |
| `--bg-2` (superficie terciaria)   | `background.raised.high`                | `$hue.neutral.600` (#1f1f25) |
| `--bg-4`/`--bg-5` (relleno fuerte)| `background.raised.max`                 | `$hue.neutral.500` (#2a2a30) |
| `--bg-hover` / `--bg-active`      | `background.action|formfield.$hovered|$pressed` | rampa `interactive`/`raised` |
| `--dialog-fill-0` (relleno de diálogo) | `@dialog.background.base`          | `$background.raised.max` (#2a2a30) |
| `--text-primary`                  | `text.base`                             | `$hue.neutral.200` (#e6e4e0) |
| `--text-secondary`                | `text.muted`                            | `$hue.neutral.300` (#b6b5b2) |
| `--text-disabled`                 | `text.faint` (y `$disabled` de acción/campo) | `$hue.neutral.400` (#8b8b93) |
| `--border-base`                   | `border.base`                           | `#33333a`                    |
| `--primary` (acción)              | hue `interactive` (= `blue`)            | rampa 100–900                |
| `--success`                       | `text|background.feedback.success`      | familia `green`              |
| `--warning`                       | `text|background.feedback.warning`      | familia `accent` (= `orange`) |
| `--danger`                        | `text|background.feedback.error`        | familia `red`                |
| `--info`                          | `text|background.feedback.info`         | familia `interactive` (= `blue`) |
| rampa de marca (`--aou-*`, invierte en oscuro) | `dark.hue.*`               | rampas 100–900; en tema oscuro los pasos claros (100–300) van a texto y los oscuros (500–900) a superficie |

Roles del catálogo **sin equivalente en el esquema v2.1.2** (no se pueden representar; una clave
para ellos sería descartada): `--border-light` y `--border-special` (el contrato solo expone
`border.base`), la rampa de marca de 10 pasos como escala propia, y los neutros casi inversos
`--bg-8..10`.

## Requisito de contraste

Todo texto de lectura (cuerpo, etiquetas, sintaxis, feedback y texto de acción sobre su fondo de
cada estado) debe cumplir **≥ 4.5:1 (WCAG AA)** contra `background.base`. Valores verificados
numéricamente (relación de contraste WCAG):

| Par                                        | Ratio  |
| ------------------------------------------ | ------ |
| `text.base` (#e6e4e0) sobre `background.base` | 15.57 |
| `text.muted` (#b6b5b2) sobre `background.base` | 9.64 |
| `text.faint` (#8b8b93) sobre `background.base` | 5.85 |
| `text.muted` / `text.faint` sobre `raised.base` / `raised.high` | ≥ 4.85 |
| texto destructivo (#0a0a0d) sobre relleno `red.200` | 7.47 |
| feedback `error/warning/success/info` (base y muted) | ≥ 7.47 |
| estados de acción (6 estados × 3 variantes) | ≥ 4.5 (verificado por el test) |

**Excepción conocida, declarada explícitamente:** `text.faint` (rol de texto deshabilitado)
sobre el relleno de diálogo `$background.raised.max` (#2a2a30) queda en **4.22:1**, bajo el
umbral de 4.5:1. El catálogo AionUi trata el texto deshabilitado como rol exento de contraste
(WCAG exime controles deshabilitados); con la rampa gris actual no hay paso entre `neutral.400`
(#8b8b93) y `neutral.500` (#2a2a30) que suba ese par a 4.5:1 sin cambiar la identidad de la
paleta. Si algún día el texto deshabilitado necesita renderizarse sobre diálogos, se debe subir
`text.faint` a un paso más claro o renunciar al relleno elevado del diálogo.

## Cómo sobreescribir el tema

1. Crea tu propio tema en el directorio de configuración de OpenCode (p. ej.
   `~/.config/opencode/themes/mi-tema.json`) copiando `perfeckcode.json` como base.
2. Mantén la coherencia de familia: roles relacionados usan la misma familia de hue (feedback de
   error→`red`, advertencia→`accent/orange`, éxito→`green`, info→`interactive/blue`; los roles de
   texto solo usan la rampa `neutral`).
3. Respeta el requisito de contraste de la sección anterior y verifica con el test:

   ```sh
   cd internal/assets/opencode/v2 && bun test tests/theme.test.ts
   ```

   El test valida: conjunto completo de tokens (nada falta y nada sobra), referencias `$…`
   resolubles (una referencia a un hue inexistente falla), sin ciclos, dirección de las rampas
   y contraste ≥ 4.5:1 de los pares de texto declarados.
4. Recuerda: una clave no aceptada por el esquema se descarta en silencio — un tema que "no
   aplica" un token puede verse igual al por defecto sin ningún error.

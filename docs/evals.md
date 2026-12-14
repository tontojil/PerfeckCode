# Evals de enrutamiento de skills

PerfeckCode instala el árbol de skills embebido (`internal/assets/skills`,
conteos en `contracts/manifest.json`), pero ninguna prueba verifica que un agente
elija la skill correcta frente a un pedido real. `evals/skills-routing.json`
existe para eso: casos de enrutamiento que se validan en CI con
`go test ./internal/catalog -run SkillsRouting`.

## Formato

```json
{
  "$schema": "./skills-routing.schema.json",
  "description": "...",
  "cases": [
    {
      "id": "sr-001",
      "prompt": "pedido realista que un usuario escribiría tal cual",
      "expected_skill": "nombre-del-directorio-de-la-skill",
      "should_trigger": true,
      "notes": "por qué este prompt debe (o no) enrutar ahí"
    }
  ]
}
```

| Campo | Qué es |
|---|---|
| `id` | Identificador estable `sr-###`; no se repite. |
| `prompt` | Pedido realista, en español, de al menos 20 caracteres. No es la descripción de la skill parafraseada: es lo que un usuario tipearía. |
| `expected_skill` | Nombre del directorio de la skill (`internal/assets/skills/<nombre>/` o `internal/assets/skills/contrib/<nombre>/`). |
| `should_trigger` | `true`: el prompt debe activar la skill. `false`: el prompt menciona el tema pero **no** debe activarla (caso de distinción fina). |
| `notes` | Por qué el prompt enruta ahí, y en los `false`, qué distingue al caso del que sí dispara. |

El formato viene de `AgriciDaniel/claude-ads` (`evals/*.json`, licencia MIT):
se adopta el formato, no el contenido de sus casos.

## Por qué el enrutamiento se prueba aparte de la corrección

- La **corrección** de una skill es si su contenido hace bien el trabajo
  una vez activada: se evalúa caso a caso, con juicio humano o de modelo.
- El **enrutamiento** es si el agente elige la skill correcta al leer el
  pedido: es un problema de nombres, descripciones y disparadores, y se
  puede verificar de forma determinista (¿la skill existe en el embed?,
  ¿el caso es válido?).
- Mezclar ambos hace los evals lentos y subjetivos; separarlos permite
  detectar en CI los defectos baratos (skill inexistente, caso inválido,
  descripciones que no disparan) sin ejecutar ningún modelo.

## Cómo agregar un caso

1. Elige la skill y escribe un prompt que un usuario real tipearía, sin
   copiar la descripción de la skill.
2. Agrega la entrada a `evals/skills-routing.json` con el siguiente `id`
   libre de la secuencia `sr-###`.
3. Si el caso es de distinción (`should_trigger: false`), explica en
   `notes` qué diferencia a ese prompt de uno que sí debe disparar la skill.
4. Corre el test:

```bash
go test ./internal/catalog -run SkillsRouting -v
```

El test falla si el JSON es inválido, falta el schema, un `id` se repite,
`expected_skill` no existe en el árbol embebido, falta `should_trigger`,
el prompt es demasiado corto o hay menos de 12 casos; siempre imprime el
`id` de cada caso ofensor.

## Artefacto de repositorio, no asset instalable

`evals/` vive en la raíz del repositorio y **no** está bajo
`internal/assets/`, por lo que no entra al `go:embed`, no cambia el
contrato de conteos de `contracts/manifest.json` y nunca se instala en el
home del usuario. Es material de desarrollo y CI del propio PerfeckCode.

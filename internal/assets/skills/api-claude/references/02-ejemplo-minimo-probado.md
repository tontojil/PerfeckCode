## Ejemplo minimo probado

Ejemplo en Python con SDK oficial. Requiere `pip install anthropic` y
variable `ANTHROPIC_API_KEY`. Sintaxis verificada contra `python/claude-api/README.md`
de esta skill. No ejecuta red en revision estatica, solo validacion de importacion.

```python
# Ejemplo minimo: una llamada a Messages API
from anthropic import Anthropic

client = Anthropic()  # Lee ANTHROPIC_API_KEY del entorno
resp = client.messages.create(
    model="claude-opus-5",
    max_tokens=256,
    messages=[{"role": "user", "content": "Resume en una linea que es una API REST."}],
)
print(resp.content[0].text)
```

Ejemplo en cURL. Requiere cabeceras `x-api-key` y `anthropic-version`.

```bash
curl https://api.anthropic.com/v1/messages \
  -H "x-api-key: $ANTHROPIC_API_KEY" \
  -H "anthropic-version: 2023-06-01" \
  -H "content-type: application/json" \
  -d '{
    "model": "claude-opus-5",
    "max_tokens": 256,
    "messages": [{"role": "user", "content": "Hola"}]
  }'
```

Ejemplo en TypeScript con SDK oficial. Requiere `npm install @anthropic-ai/sdk`.

```typescript
import Anthropic from "@anthropic-ai/sdk";

const client = new Anthropic();
const msg = await client.messages.create({
  model: "claude-opus-5",
  maxTokens: 256,
  messages: [{ role: "user", content: "Hola" }],
});
console.log(msg.content);
```

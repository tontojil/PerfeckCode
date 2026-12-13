// Package finding define el contrato único de hallazgo de PerfeckCode y la
// lógica determinista que lo rodea: normalización de severidad, scoring,
// deduplicación exacta y votación entre N corridas de revisión.
//
// Los LLM razonan sobre los hallazgos; este paquete calcula. El mismo
// conjunto de hallazgos produce siempre el mismo orden y el mismo veredicto,
// así el resultado es auditable, testeable y consumible por CI.
//
// Diseño adaptado de openai/codex-security (Apache-2.0) para el esquema, los
// roles de evidencia y la rúbrica de severidad; la forma del motor de scoring
// (pesos base, multiplicadores, umbrales por severidad, alias y deduplicación
// exacta) está inspirada en Agent-Field/pr-af, que no tiene LICENSE: se tomó
// solo la idea, sin copiar texto ni código.
package finding

// Severity es la etiqueta canónica de severidad de un hallazgo. Es la etiqueta
// de salida de toda la lógica del paquete: NormalizeSeverity, Score y Vote
// solo emiten estos cinco valores.
type Severity string

const (
	SeverityCritical      Severity = "critical"
	SeverityHigh          Severity = "high"
	SeverityMedium        Severity = "medium"
	SeverityLow           Severity = "low"
	SeverityInformational Severity = "informational"
)

// DefaultSeverity es el valor por defecto documentado cuando la etiqueta de
// entrada es vacía o un alias desconocido. La elección es conservadora a
// propósito: una etiqueta que no se puede mapear es una etiqueta sin prueba,
// y la prueba faltante no es seguridad — nunca infla la prioridad ni puede
// ocultar trabajo de verificación posterior (el hallazgo sigue existiendo,
// solo no reclama una severidad que nadie demostró).
const DefaultSeverity = SeverityInformational

// severityAliases mapea variantes que emiten los revisores LLM (mayúsculas,
// vocabularios de PR-review, etiquetas triviales) a la etiqueta canónica.
// La clave se compara en minúsculas y sin espacios de borde.
var severityAliases = map[string]Severity{
	"critical":      SeverityCritical,
	"blocker":       SeverityCritical,
	"high":          SeverityHigh,
	"important":     SeverityHigh,
	"major":         SeverityHigh,
	"medium":        SeverityMedium,
	"suggestion":    SeverityMedium,
	"low":           SeverityLow,
	"minor":         SeverityLow,
	"informational": SeverityInformational,
	"info":          SeverityInformational,
	"nitpick":       SeverityInformational,
	"trivia":        SeverityInformational,
	"trivial":       SeverityInformational,
}

// NormalizeSeverity convierte cualquier etiqueta de severidad emitida por un
// revisor en la etiqueta canónica. Normaliza mayúsculas/minúsculas y recorta
// espacios; un alias desconocido o una cadena vacía caen en DefaultSeverity.
func NormalizeSeverity(raw string) Severity {
	if sev, ok := severityAliases[normalizeLabel(raw)]; ok {
		return sev
	}
	return DefaultSeverity
}

func normalizeLabel(s string) string {
	return trimAsciiSpace(lowerAscii(s))
}

// lowerAscii y trimAsciiSpace evitan dependencias de Unicode: las etiquetas
// del contrato son ASCII y así la normalización queda reproducible byte a
// byte en cualquier plataforma.
func lowerAscii(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + ('a' - 'A')
		}
	}
	return string(b)
}

func trimAsciiSpace(s string) string {
	start := 0
	for start < len(s) && isSpace(s[start]) {
		start++
	}
	end := len(s)
	for end > start && isSpace(s[end-1]) {
		end--
	}
	return s[start:end]
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'
}

// rank ordena las severidades canónicas de mayor a menor gravedad. Lo usan
// el desempate de Vote y los ordenamientos estables de ScoreFindings.
func rank(s Severity) int {
	switch s {
	case SeverityCritical:
		return 4
	case SeverityHigh:
		return 3
	case SeverityMedium:
		return 2
	case SeverityLow:
		return 1
	default:
		return 0
	}
}

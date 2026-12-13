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

// Finding es la representación Go de un hallazgo conforme a
// schemas/finding.schema.json (contrato único para los cuatro CLI). Las
// etiquetas JSON coinciden exactamente con el esquema, así un hallazgo
// escrito por cualquier agente revisor decodifica aquí sin traducción.
type Finding struct {
	ID                 string         `json:"id"`
	RuleID             string         `json:"ruleId"`
	Severity           string         `json:"severity"` // etiqueta cruda; normalizar con NormalizeSeverity
	Confidence         float64        `json:"confidence"`
	Path               string         `json:"path"`
	LineStart          int            `json:"lineStart"`
	LineEnd            int            `json:"lineEnd"`
	Title              string         `json:"title"`
	Body               string         `json:"body"`
	CodeEvidence       []CodeEvidence `json:"codeEvidence"`
	RootCause          RootCause      `json:"rootCause"`
	RemediationTests   []string       `json:"remediationTests,omitempty"`
	PreventiveControls []string       `json:"preventiveControls,omitempty"`
	Status             string         `json:"status"`
}

// CodeEvidence es un fragmento de código con rol tipado que prueba un paso
// del razonamiento del hallazgo. Cada item tiene un `id` estable dentro del
// hallazgo; rootCause.evidenceRefs lo cita en orden entrada → resultado.
type CodeEvidence struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Path        string `json:"path"`
	StartLine   int    `json:"startLine"`
	EndLine     int    `json:"endLine"`
	Language    string `json:"language,omitempty"`
	Role        string `json:"role"`
	Code        string `json:"code"`
	Explanation string `json:"explanation"`
}

// RootCause explica en lenguaje llano el invariante violado y cita, en orden
// desde la entrada del usuario hasta el resultado, los ids de codeEvidence
// que lo prueban.
type RootCause struct {
	Summary      string   `json:"summary"`
	EvidenceRefs []string `json:"evidenceRefs"`
}

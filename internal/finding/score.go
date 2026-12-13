package finding

import "strconv"

// Pesos base por severidad canónica. Escala 0..1: el puntaje de un hallazgo
// es peso × confianza, así un hallazgo no puede puntuar más alto que su peso.
var BaseWeights = map[Severity]float64{
	SeverityCritical:      1.0,
	SeverityHigh:          0.7,
	SeverityMedium:        0.4,
	SeverityLow:           0.2,
	SeverityInformational: 0.1,
}

// ConfidenceThresholds por severidad: el umbral mínimo de confianza para que
// el hallazgo sobreviva el filtro previo al ranking. Las severidades graves
// aceptan confianza más baja (no se cuelan los graves por falta de prueba),
// las triviales exigen más respaldo antes de ocupar espacio en el reporte.
var ConfidenceThresholds = map[Severity]float64{
	SeverityCritical:      0.2,
	SeverityHigh:          0.3,
	SeverityMedium:        0.4,
	SeverityLow:           0.4,
	SeverityInformational: 0.5,
}

// defaultBaseWeight y defaultConfidenceThreshold aplican cuando la severidad
// normalizada no tiene entrada en las tablas. Hoy no ocurre (las tablas cubren
// las cinco canónicas), pero la regla está fijada para que el fallback nunca
// sea silencioso-undefined.
const (
	defaultBaseWeight          = 0.1
	defaultConfidenceThreshold = 0.5
)

// Multipliers con nombre: factores deterministas que un pipeline puede
// aplicar sobre el puntaje base cuando la condición correspondiente está
// probada (por ejemplo, una segunda corrida que confirma la explotación).
// Un nombre desconocido se ignora; el puntaje no cambia.
var Multipliers = map[string]float64{
	"confirmed_evidence":  1.3, // una corrida independiente confirmó la explotación
	"challenged_evidence": 0.5, // una corrida independiente refutó el hallazgo
}

// Round3 redondea a 3 decimales con la semántica de redondeo a la más
// cercana con empates a par (round-half-to-even) sobre el valor decimal,
// igual que round(x, 3) de Python: formatear con precisión fija y re-parsear
// es redondeo correcto sin acumular el error de x*pow.
func Round3(x float64) float64 {
	v, _ := strconv.ParseFloat(strconv.FormatFloat(x, 'f', 3, 64), 64)
	return v
}

// Score calcula el puntaje determinista de un hallazgo: peso base de su
// severidad normalizada × confianza, redondeado a 3 decimales. Devuelve
// también si el hallazgo supera el umbral de confianza de su severidad; un
// hallazgo bajo el umbral se descarta antes de rankear.
func Score(f Finding) (score float64, kept bool) {
	sev := NormalizeSeverity(f.Severity)
	base, ok := BaseWeights[sev]
	if !ok {
		base = defaultBaseWeight
	}
	threshold, ok := ConfidenceThresholds[sev]
	if !ok {
		threshold = defaultConfidenceThreshold
	}
	return Round3(base * f.Confidence), f.Confidence >= threshold
}

// ApplyMultipliers aplica sobre un puntaje los multiplicadores activos
// indicados por nombre, en el orden dado, y redondea el resultado a 3
// decimales. Un nombre sin entrada en Multipliers se ignora (documentado).
func ApplyMultipliers(score float64, active ...string) float64 {
	for _, name := range active {
		if m, ok := Multipliers[name]; ok {
			score *= m
		}
	}
	return Round3(score)
}

// ScoredFinding es un hallazgo que sobrevivió el umbral, con su puntaje.
type ScoredFinding struct {
	Finding
	Score float64 `json:"score"`
}

// ScoreFindings puntúa, descarta los hallazgos bajo el umbral de su
// severidad y ordena el resultado por puntaje descendente de forma estable
// (los empates conservan el orden de entrada). No deduplica: para eso está
// DeduplicateExact, y el pipeline decide el orden deduplicar → puntuar.
func ScoreFindings(findings []Finding) []ScoredFinding {
	scored := make([]ScoredFinding, 0, len(findings))
	for _, f := range findings {
		score, kept := Score(f)
		if !kept {
			continue
		}
		scored = append(scored, ScoredFinding{Finding: f, Score: score})
	}
	// Ordenamiento estable con comparador estricto: preserva el orden de
	// entrada entre hallazgos con el mismo puntaje, siempre.
	sortScoredStable(scored)
	return scored
}

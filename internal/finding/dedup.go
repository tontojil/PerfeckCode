package finding

import (
	"sort"
	"strconv"
	"strings"
)

// sortScoredStable ordena por puntaje descendente con orden estable.
func sortScoredStable(scored []ScoredFinding) {
	sort.SliceStable(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})
}

// DeduplicationKey devuelve la clave estable de deduplicación de un hallazgo:
// ruta + rango de líneas + severidad normalizada. Dos hallazgos con la misma
// clave son el mismo defecto reportado dos veces (por ejemplo dos CLI con
// distinta capitalización de la severidad); cambiar cualquier otro campo no
// colapsa el hallazgo. Formato de texto con separador \x00 para poder
// registrar la clave en logs y CI sin ambigüedad.
func DeduplicationKey(f Finding) string {
	var b strings.Builder
	b.WriteString(f.Path)
	b.WriteByte(0)
	b.WriteString(strconv.Itoa(f.LineStart))
	b.WriteByte(0)
	b.WriteString(strconv.Itoa(f.LineEnd))
	b.WriteByte(0)
	b.WriteString(string(NormalizeSeverity(f.Severity)))
	return b.String()
}

// DeduplicateExact elimina duplicados exactos conservando la primera
// aparición y el orden de entrada. La comparación es por código, no por LLM:
// los casi-duplicados (otra línea, otra severidad, otra ruta) sobreviven
// porque pueden ser defectos distintos que un revisor humano debe ver.
func DeduplicateExact(findings []Finding) []Finding {
	seen := make(map[string]struct{}, len(findings))
	deduped := make([]Finding, 0, len(findings))
	for _, f := range findings {
		key := DeduplicationKey(f)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		deduped = append(deduped, f)
	}
	return deduped
}

package finding

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"regexp"

	"testing"
)

// ---- Normalización de alias de severidad ------------------------------------

func TestNormalizeSeverity(t *testing.T) {
	cases := []struct {
		in   string
		want Severity
	}{
		// Canónicos, con y sin mayúsculas/espacios.
		{"critical", SeverityCritical},
		{"CRITICAL", SeverityCritical},
		{"  high  ", SeverityHigh},
		{"Medium", SeverityMedium},
		{"low", SeverityLow},
		{"informational", SeverityInformational},
		// Alias.
		{"blocker", SeverityCritical},
		{"important", SeverityHigh},
		{"major", SeverityHigh},
		{"suggestion", SeverityMedium},
		{"minor", SeverityLow},
		{"info", SeverityInformational},
		{"nitpick", SeverityInformational},
		{"trivia", SeverityInformational},
		{"trivial", SeverityInformational},
		// Desconocidos y vacíos: caen al valor por defecto documentado.
		{"", DefaultSeverity},
		{"desconocido", DefaultSeverity},
		{"P3", DefaultSeverity},
	}
	for _, tc := range cases {
		if got := NormalizeSeverity(tc.in); got != tc.want {
			t.Errorf("NormalizeSeverity(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// ---- Score determinista ------------------------------------------------------

func TestScoreMonotonicity(t *testing.T) {
	order := []Severity{SeverityCritical, SeverityHigh, SeverityMedium, SeverityLow, SeverityInformational}
	for _, conf := range []float64{0.6, 0.75, 0.9} { // por encima de todos los umbrales
		prev := 1e9
		for _, sev := range order {
			score, keep := Score(Finding{Severity: string(sev), Confidence: conf})
			if !keep {
				t.Fatalf("Score(%s, %.1f) debe superar su umbral", sev, conf)
			}
			if score >= prev {
				t.Errorf("score(%s)=%.3f no es menor que el de la severidad superior (%.3f)", sev, score, prev)
			}
			prev = score
		}
	}
}

func TestScoreThresholdBoundaries(t *testing.T) {
	cases := []struct {
		sev     Severity
		exact   float64 // confidence == umbral: se conserva
		below   float64 // confidence < umbral: se descarta
		atScore float64 // puntaje esperado en el umbral (base × umbral, 3 decimales)
	}{
		{SeverityCritical, 0.2, 0.199, 0.2},
		{SeverityHigh, 0.3, 0.299, 0.21},
		{SeverityMedium, 0.4, 0.399, 0.16},
		{SeverityLow, 0.4, 0.399, 0.08},
		{SeverityInformational, 0.5, 0.499, 0.05},
	}
	for _, tc := range cases {
		score, keep := Score(Finding{Severity: string(tc.sev), Confidence: tc.exact})
		if !keep {
			t.Errorf("%s con confidence %.3f (== umbral) debe conservarse", tc.sev, tc.exact)
		}
		if score != tc.atScore {
			t.Errorf("score(%s, %.3f) = %.3f, want %.3f", tc.sev, tc.exact, score, tc.atScore)
		}
		if _, keep := Score(Finding{Severity: string(tc.sev), Confidence: tc.below}); keep {
			t.Errorf("%s con confidence %.3f (< umbral) debe descartarse", tc.sev, tc.below)
		}
	}
}

func TestScoreFindingsFiltersAndSorts(t *testing.T) {
	in := []Finding{
		{ID: "f1", Severity: "low", Confidence: 0.9},      // 0.18, se conserva
		{ID: "f2", Severity: "critical", Confidence: 0.1}, // bajo el umbral 0.2: fuera
		{ID: "f3", Severity: "high", Confidence: 0.9},     // 0.63, primero
		{ID: "f4", Severity: "medium", Confidence: 0.5},   // 0.20, segundo
	}
	got := ScoreFindings(in)
	if len(got) != 3 {
		t.Fatalf("ScoreFindings devolvió %d hallazgos, want 3 (f2 bajo el umbral)", len(got))
	}
	wantOrder := []string{"f3", "f4", "f1"}
	for i, want := range wantOrder {
		if got[i].ID != want {
			t.Errorf("posición %d = %s, want %s", i, got[i].ID, want)
		}
	}
	if got[1].Score <= got[2].Score {
		t.Errorf("orden descendente violado: %.3f luego %.3f", got[1].Score, got[2].Score)
	}
}

func TestApplyMultipliers(t *testing.T) {
	base := 0.7 * 0.9 // high × 0.9
	if got := ApplyMultipliers(base, "confirmed_evidence"); got != Round3(base*1.3) {
		t.Errorf("ApplyMultipliers confirmed = %.3f, want %.3f", got, Round3(base*1.3))
	}
	if got := ApplyMultipliers(base, "challenged_evidence"); got != Round3(base*0.5) {
		t.Errorf("ApplyMultipliers challenged = %.3f, want %.3f", got, Round3(base*0.5))
	}
	// Sin multiplicadores activos el puntaje no cambia; nombre desconocido se ignora (documentado).
	if got := ApplyMultipliers(base); got != base {
		t.Errorf("ApplyMultipliers sin argumentos = %.3f, want %.3f", got, base)
	}
	if got := ApplyMultipliers(base, "no_existe"); got != base {
		t.Errorf("multiplicador desconocido debe ignorarse: %.3f, want %.3f", got, base)
	}
}

// ---- Deduplicación exacta ----------------------------------------------------

func TestDeduplicationKeyStable(t *testing.T) {
	f := Finding{Path: "internal/app/x.go", LineStart: 3, LineEnd: 7, Severity: "HIGH"}
	if DeduplicationKey(f) != DeduplicationKey(f) {
		t.Error("la clave de deduplicación no es estable para la misma entrada")
	}
	// La severidad se normaliza en la clave: HIGH y high colisionan.
	if DeduplicationKey(f) != DeduplicationKey(Finding{Path: f.Path, LineStart: 3, LineEnd: 7, Severity: "high"}) {
		t.Error("la clave debe normalizar la severidad")
	}
}

func TestDeduplicateExact(t *testing.T) {
	in := []Finding{
		{ID: "a", Path: "a.go", LineStart: 1, LineEnd: 2, Severity: "high"},
		{ID: "b", Path: "a.go", LineStart: 1, LineEnd: 2, Severity: "HIGH"},   // duplicado exacto de a
		{ID: "c", Path: "a.go", LineStart: 1, LineEnd: 3, Severity: "high"},   // casi-duplicado: lineEnd distinto
		{ID: "d", Path: "a.go", LineStart: 1, LineEnd: 2, Severity: "medium"}, // casi-duplicado: severidad distinta
		{ID: "e", Path: "b.go", LineStart: 1, LineEnd: 2, Severity: "high"},   // casi-duplicado: ruta distinta
		{ID: "f", Path: "a.go", LineStart: 1, LineEnd: 3, Severity: "high"},   // duplicado exacto de c
	}
	got := DeduplicateExact(in)
	wantIDs := []string{"a", "c", "d", "e"}
	var gotIDs []string
	for _, f := range got {
		gotIDs = append(gotIDs, f.ID)
	}
	if !reflect.DeepEqual(gotIDs, wantIDs) {
		t.Errorf("DeduplicateExact = %v, want %v (conserva el primero y el orden)", gotIDs, wantIDs)
	}
}

// ---- Votación entre N corridas -----------------------------------------------

func TestVote(t *testing.T) {
	cases := []struct {
		name     string
		votes    []string
		wantSev  Severity
		wantKeep bool
		wantErr  error
	}{
		{"N impar, mayoría simple", []string{"high", "high", "medium"}, SeverityHigh, true, nil},
		{"N par, empate gana la más alta", []string{"high", "medium", "high", "medium"}, SeverityHigh, true, nil},
		{"empate critical vs high gana critical", []string{"critical", "high", "critical", "high"}, SeverityCritical, true, nil},
		{"las exclusiones pierden el empate", []string{"excluded", "excluded", "high", "medium", "medium"}, SeverityMedium, true, nil},
		{"las exclusiones ganan por conteo", []string{"excluded", "excluded", "excluded", "high", "medium"}, "", false, nil},
		{"todas excluidas", []string{"excluded", "excluded"}, "", false, nil},
		{"sin votos", nil, "", false, ErrNoVotes},
		{"voto inválido", []string{"high", "gatito"}, "", false, ErrInvalidVote},
		{"votos con mayúsculas y espacios", []string{" High ", "HIGH", "medium"}, SeverityHigh, true, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sev, keep, err := Vote(tc.votes)
			if !errors.Is(err, tc.wantErr) && !reflect.DeepEqual(err, tc.wantErr) {
				t.Fatalf("Vote(%v) error = %v, want %v", tc.votes, err, tc.wantErr)
			}
			if sev != tc.wantSev || keep != tc.wantKeep {
				t.Errorf("Vote(%v) = (%q, %v), want (%q, %v)", tc.votes, sev, keep, tc.wantSev, tc.wantKeep)
			}
		})
	}
}

// ---- Validación del ejemplo contra el JSON Schema -----------------------------

// validateValue valida value contra una porción del schema (el subconjunto de
// keywords que usa schemas/finding.schema.json). Sin dependencias externas.
func validateValue(t *testing.T, schema any, value any, where string) {
	t.Helper()
	node, ok := schema.(map[string]any)
	if !ok {
		t.Fatalf("schema en %s no es un objeto", where)
	}
	if allOf, ok := node["allOf"].([]any); ok {
		for i, sub := range allOf {
			validateValue(t, sub, value, fmt.Sprintf("%s.allOf[%d]", where, i))
		}
	}
	if typ, ok := node["type"].(string); ok {
		if !checkType(t, typ, value, where) {
			return
		}
	}
	if en := node["enum"]; en != nil {
		found := false
		for _, opt := range en.([]any) {
			if reflect.DeepEqual(opt, value) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s = %v no está en el enum %v", where, value, en)
		}
	}
	if min, ok := node["minimum"].(float64); ok {
		if v, isNum := value.(float64); isNum && v < min {
			t.Errorf("%s = %v es menor que el mínimo %v", where, value, min)
		}
	}
	if max, ok := node["maximum"].(float64); ok {
		if v, isNum := value.(float64); isNum && v > max {
			t.Errorf("%s = %v es mayor que el máximo %v", where, value, max)
		}
	}
	if minLen, ok := node["minLength"].(float64); ok {
		if s, isStr := value.(string); isStr && len([]rune(s)) < int(minLen) {
			t.Errorf("%s = %q es más corto que minLength=%v", where, s, minLen)
		}
	}
	if pat, ok := node["pattern"].(string); ok {
		if s, isStr := value.(string); isStr {
			re, err := regexp.Compile(pat)
			if err != nil {
				t.Fatalf("patrón de schema no compilable en %s: %v", where, err)
			}
			if !re.MatchString(s) {
				t.Errorf("%s = %q no cumple el patrón %q", where, s, pat)
			}
		}
	}
	if minItems, ok := node["minItems"].(float64); ok {
		if arr, isArr := value.([]any); isArr && len(arr) < int(minItems) {
			t.Errorf("%s tiene %d elementos, menos que minItems=%v", where, len(arr), minItems)
		}
	}
	props, _ := node["properties"].(map[string]any)
	if items, ok := node["items"]; ok {
		arr, isArr := value.([]any)
		if !isArr {
			return
		}
		for i, el := range arr {
			validateValue(t, items, el, fmt.Sprintf("%s[%d]", where, i))
		}
	}
	obj, isObj := value.(map[string]any)
	if !isObj {
		return
	}
	for _, req := range strList(node["required"]) {
		if _, present := obj[req]; !present {
			t.Errorf("a %s le falta la propiedad requerida %q", where, req)
		}
	}
	if ap, set := node["additionalProperties"]; set && ap == false {
		for k := range obj {
			if _, known := props[k]; !known {
				t.Errorf("%s tiene la propiedad adicional no permitida %q", where, k)
			}
		}
	}
	for name, sub := range props {
		if el, present := obj[name]; present {
			validateValue(t, sub, el, where+"."+name)
		}
	}
}

func checkType(t *testing.T, typ string, value any, where string) bool {
	t.Helper()
	switch typ {
	case "object":
		if _, ok := value.(map[string]any); !ok {
			t.Errorf("%s debería ser object", where)
			return false
		}
	case "array":
		if _, ok := value.([]any); !ok {
			t.Errorf("%s debería ser array", where)
			return false
		}
	case "string":
		if _, ok := value.(string); !ok {
			t.Errorf("%s debería ser string", where)
			return false
		}
	case "number":
		if _, ok := value.(float64); !ok {
			t.Errorf("%s debería ser number", where)
			return false
		}
	case "integer":
		v, ok := value.(float64)
		if !ok || v != float64(int64(v)) {
			t.Errorf("%s debería ser integer", where)
			return false
		}
	default:
		t.Fatalf("tipo de schema no soportado por el validador de prueba: %q", typ)
	}
	return true
}

func strList(v any) []string {
	raw, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, el := range raw {
		if s, ok := el.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func TestExampleValidatesAgainstSchema(t *testing.T) {
	schemaRaw, err := os.ReadFile("../../schemas/finding.schema.json")
	if err != nil {
		t.Fatalf("leyendo el schema: %v", err)
	}
	var schema any
	if err := json.Unmarshal(schemaRaw, &schema); err != nil {
		t.Fatalf("el schema no es JSON válido: %v", err)
	}
	exampleRaw, err := os.ReadFile("../../schemas/finding.example.json")
	if err != nil {
		t.Fatalf("leyendo el ejemplo: %v", err)
	}
	var example any
	if err := json.Unmarshal(exampleRaw, &example); err != nil {
		t.Fatalf("el ejemplo no es JSON válido: %v", err)
	}
	validateValue(t, schema, example, "$")

	// Comprobaciones cruzadas que JSON Schema no puede expresar: cada
	// evidenceRefs apunta a un id de codeEvidence existente.
	var f Finding
	if err := json.Unmarshal(exampleRaw, &f); err != nil {
		t.Fatalf("el ejemplo no decodifica en finding.Finding: %v", err)
	}
	ids := map[string]bool{}
	for _, ce := range f.CodeEvidence {
		ids[ce.ID] = true
	}
	if len(f.RootCause.EvidenceRefs) == 0 {
		t.Error("rootCause.evidenceRefs no debe estar vacío en el ejemplo")
	}
	for _, ref := range f.RootCause.EvidenceRefs {
		if !ids[ref] {
			t.Errorf("rootCause.evidenceRefs cita %q, que no existe en codeEvidence", ref)
		}
	}
	// La severidad del ejemplo se normaliza a sí misma (etiqueta canónica).
	if NormalizeSeverity(f.Severity) != Severity(f.Severity) {
		t.Errorf("la severidad del ejemplo %q no es canónica", f.Severity)
	}
	// Los ids de codeEvidence son estables y únicos dentro del hallazgo.
	if len(ids) != len(f.CodeEvidence) {
		t.Error("hay ids de codeEvidence repetidos en el ejemplo")
	}
}

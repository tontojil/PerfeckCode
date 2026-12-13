package finding

import "errors"

var (
	// ErrNoVotes indica que la votación se llamó sin votos.
	ErrNoVotes = errors.New("finding: la votación recibió cero votos")
	// ErrInvalidVote indica una etiqueta de voto que no es una severidad
	// canónica (ni alias reconocido) ni "excluded".
	ErrInvalidVote = errors.New("finding: voto con etiqueta no reconocida")
)

// VoteLabelExcluded es la etiqueta que una corrida de revisión usa para
// declarar que el hallazgo no es un defecto de seguridad y debe excluirse.
const VoteLabelExcluded = "excluded"

// Vote resuelve la severidad final de un hallazgo a partir de los veredictos
// de N corridas independientes de revisión sobre la misma entrada.
//
// Reglas (adaptadas de la clasificación por votación de openai/codex-security):
//   - Gana la severidad más común.
//   - En empate gana la más grave (critical > high > medium > low >
//     informational).
//   - La exclusión es un voto aparte: puede ganar por conteo, pero pierde
//     los empates contra cualquier severidad evaluada.
//   - Si gana la exclusión (estrictamente más votos "excluded" que la
//     severidad más votada, o todas excluidas), el hallazgo queda excluido:
//     devuelve keep=false y una severidad vacía.
//
// Las etiquetas se aceptan en cualquier capitalización y con espacios de
// borde; una etiqueta no reconocida aborta con ErrInvalidVote para que el
// fallo sea visible en vez de doblar el voto hacia un valor por defecto.
func Vote(votes []string) (Severity, bool, error) {
	if len(votes) == 0 {
		return "", false, ErrNoVotes
	}
	counts := make(map[Severity]int, 5)
	excluded := 0
	for _, raw := range votes {
		label := normalizeLabel(raw)
		if label == VoteLabelExcluded {
			excluded++
			continue
		}
		if sev, ok := severityAliases[label]; ok {
			counts[sev]++
			continue
		}
		return "", false, ErrInvalidVote
	}
	if len(counts) == 0 {
		return "", false, nil
	}
	// Severidad más votada; el desempate va hacia la mayor gravedad,
	// recorriendo las severidades de mayor a menor rango.
	var winner Severity
	for _, sev := range []Severity{SeverityCritical, SeverityHigh, SeverityMedium, SeverityLow, SeverityInformational} {
		if counts[sev] == 0 {
			continue
		}
		if counts[sev] > counts[winner] {
			winner = sev
		}
	}
	// La exclusión pierde el empate: solo gana con conteo estricto.
	if excluded > counts[winner] {
		return "", false, nil
	}
	return winner, true, nil
}

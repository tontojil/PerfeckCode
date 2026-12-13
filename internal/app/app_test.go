package app

import (
	"bytes"
	"strings"
	"testing"
)

// TestExitCodes fija el contrato de códigos: uso incorrecto (sin
// subcomando o desconocido) es 1; help/version son 0. Hallazgos OCR de la PR #8.
func TestExitCodes(t *testing.T) {
	cases := []struct {
		name string
		args []string
		Code int
	}{
		{"sin subcomando", nil, 1},
		{"help", []string{"help"}, 0},
		{"version flag", []string{"--version"}, 0},
		{"desconocido", []string{"nope"}, 1},
		{"verify", []string{"verify"}, 0},
	}
	for _, tc := range cases {
		var out, errb bytes.Buffer
		if got := Run(tc.args, &out, &errb); got != tc.Code {
			t.Fatalf("%s: exit = %d, se esperaba %d (out=%q err=%q)", tc.name, got, tc.Code, out.String(), errb.String())
		}
	}
}

// TestVerifyHelpMatchesFlags garantiza que la ayuda no promete que
// verify carece de --installed: ambos subcomandos comparten flags.
func TestVerifyHelpMatchesFlags(t *testing.T) {
	if !strings.Contains(usage, "Alias de doctor") {
		t.Fatal("la ayuda de verify debe describir el alias con los mismos flags")
	}
}

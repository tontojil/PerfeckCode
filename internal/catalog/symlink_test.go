package catalog

import (
	"os"
	"strings"
	"testing"
)

// TestRootClaudeMdIsSymlinkToAgents protege el CLAUDE.md de la raiz contra el
// modo de fallo de Windows: un clone con core.symlinks=false materializa el
// enlace como un archivo de texto de una linea ("AGENTS.md") y Claude Code
// lo leeria en silencio. Si el symlink se degrada a archivo regular, este
// test falla nombrando core.symlinks.
func TestRootClaudeMdIsSymlinkToAgents(t *testing.T) {
	const path = "../../CLAUDE.md"
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("CLAUDE.md de la raiz no es un symlink: es un archivo regular (%v). "+
			"El clone degrado el enlace: active el soporte de symlinks (Developer Mode en Windows "+
			"o `git config core.symlinks true` antes de clonar) y restaure el enlace con "+
			"`git checkout -- CLAUDE.md`; si no, Claude Code leeria una sola linea en silencio.", info.Mode())
	}
	target, err := os.Readlink(path)
	if err != nil {
		t.Fatal(err)
	}
	if target != "AGENTS.md" {
		t.Fatalf("CLAUDE.md debe apuntar a AGENTS.md; apunta a %q", target)
	}
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) || strings.Contains(err.Error(), "not find the file") {
			t.Fatalf("el symlink CLAUDE.md -> AGENTS.md esta roto: %v", err)
		}
		t.Fatal(err)
	}
}

package catalog

import (
	"bytes"
	"io/fs"
	"path"
	"strings"
	"testing"

	"github.com/tontojil/perfeckcode/internal/assets"
)

// Guard de EOL: el embed debe ser identico byte a byte en cualquier SO.
//
// Con core.autocrlf=true (el default de los runners windows-latest) un
// checkout materializaba CRLF en los assets de texto y esos bytes entraban
// al binario por go:embed: skills 440 B mas grandes por 110 lineas de CR,
// y un SKILL.md que cabe en el tope Codex de 8 KiB en Linux lo rompia alla.
// El atributo .gitattributes con eol=lf es la correccion; este test es el
// candado para que el proximo tipo de archivo nuevo no reintroduzca la
// clase de bug en silencio.

// eolBinaryExt lista extensiones de tipos binarios congelados en
// .gitattributes (reglas `binary` o LFS): el sniff de NUL ya los cubre,
// pero dejarlos explicitos documenta la excepcion.
var eolBinaryExt = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".pdf": true,
	".xlsx": true, ".xlsm": true, ".pptx": true,
	".exe": true, ".msi": true, ".msix": true, ".iso": true,
	".zip": true, ".7z": true, ".rar": true, ".mp4": true, ".psd": true,
}

// eolIsBinary decide si un asset es binario: extension congelada como tal,
// o sniff de NUL en los primeros 8 KiB (la heuristica de git).
func eolIsBinary(name string, raw []byte) bool {
	if eolBinaryExt[strings.ToLower(path.Ext(name))] {
		return true
	}
	sniff := raw
	if len(sniff) > 8000 {
		sniff = sniff[:8000]
	}
	return bytes.IndexByte(sniff, 0) >= 0
}

// TestAssetsNoCRLF falla si cualquier asset de texto del embed contiene un
// byte CR: en un checkout Windows eso significa que el archivo se
// materializo con CRLF y el binario de esa maquina instala assets
// distintos (y mas pesados) que el de Linux. La unica excepcion son los
// .ps1, que .gitattributes fija a CRLF en todas las plataformas a proposito
// (PowerShell los exige) y por eso son deterministas igual que el resto.
func TestAssetsNoCRLF(t *testing.T) {
	var offenders []string
	err := fs.WalkDir(assets.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || strings.HasSuffix(p, ".ps1") {
			return nil
		}
		raw, err := fs.ReadFile(assets.FS, p)
		if err != nil {
			return err
		}
		if eolIsBinary(p, raw) {
			return nil
		}
		if bytes.IndexByte(raw, '\r') >= 0 {
			offenders = append(offenders, p)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("no se puede recorrer el embed: %v", err)
	}
	for _, p := range offenders {
		t.Errorf("asset de texto con CR (fin de linea CRLF): %s; corrija .gitattributes o el origen del archivo", p)
	}
	if len(offenders) == 0 {
		t.Logf("embed sin CR en assets de texto (los .ps1 quedan fuera a proposito)")
	}
}

package catalog

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"
	"testing"

	"github.com/tontojil/perfeckcode/internal/assets"
)

// Guard S6: ningún asset de Markdown embebido puede referenciar archivos que
// no se envían. Reglas (idénticas al script de medición):
//   - extrae enlaces Markdown ](...) fuera de spans de código y de bloques
//     cercados, y rutas entre backticks con aspecto de asset relativo
//     (references/, scripts/, assets/, templates/, packs/);
//   - ignora URLs http(s)/scheme://, anclas sueltos y rutas absolutas de
//     usuario (~/, /, C:\);
//   - resuelve cada referencia contra el directorio del archivo y contra
//     todos sus ancestros dentro del árbol embebido (S6: "debe existir en
//     el árbol embebido").
//
// Solo lee assets.FS (el embed real) y su allowlist junto al propio test:
// sin git, sin red, sin rutas a la raíz del repo.
var (
	reMDLink  = regexp.MustCompile(`!?\[[^\]]*\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	reBKPath  = regexp.MustCompile("`((?i:references|scripts|assets|templates|packs)[\\w\\p{L}\\p{Nd}\\-.\\\\/]*)`")
	reFence   = regexp.MustCompile("^[ \\t]*(`{3,}|~{3,})(.*)$")
	reScheme  = regexp.MustCompile("^[a-zA-Z][a-zA-Z0-9+.\\-]*:")
	reAbsPath = regexp.MustCompile("^[A-Za-z]:")
)

func isURLorAbs(target string) bool {
	if target == "" || strings.HasPrefix(target, "#") ||
		strings.HasPrefix(target, "//") || strings.HasPrefix(target, "~") ||
		strings.HasPrefix(target, "/") || reAbsPath.MatchString(target) ||
		reScheme.MatchString(target) {
		return true
	}
	return false
}

type ref struct {
	line int
	raw  string
}

func extractRefs(text string) []ref {
	var refs []ref
	fenceOpen := false
	var fenceMark byte
	fenceLen := 0
	for lineno, line := range strings.Split(text, "\n") {
		lineno++
		inFence := fenceOpen
		if m := reFence.FindStringSubmatch(line); m != nil {
			mark := m[1][0]
			if !fenceOpen {
				fenceOpen = true
				fenceMark = mark
				fenceLen = len(m[1])
				inFence = false // la línea del fence abre, no es contenido
			} else if mark == fenceMark && len(m[1]) >= fenceLen && strings.TrimSpace(m[2]) == "" {
				fenceOpen = false
				inFence = false // la línea del fence cierra, no es contenido
			}
		}
		// segmenta la línea por backticks: los segmentos impares son código
		segs := strings.Split(line, "`")
		for i, seg := range segs {
			for _, m := range reBKPath.FindAllStringSubmatch(seg, -1) {
				refs = append(refs, ref{line: lineno, raw: m[1]})
			}
			if i%2 == 1 || inFence {
				continue // dentro de código en línea o de un bloque cercado
			}
			for _, m := range reMDLink.FindAllStringSubmatch(seg, -1) {
				if !isURLorAbs(m[1]) {
					refs = append(refs, ref{line: lineno, raw: m[1]})
				}
			}
		}
	}
	return refs
}

func refKey(raw string) string {
	base := raw
	if i := strings.IndexAny(base, "#?"); i >= 0 {
		base = base[:i]
	}
	base = strings.ReplaceAll(base, "\\", "/")
	return base
}

func readAllowlist(t *testing.T) map[string]bool {
	t.Helper()
	raw, err := os.ReadFile("assets_links_allow.txt")
	if err != nil {
		t.Fatalf("no se pudo leer assets_links_allow.txt: %v", err)
	}
	allow := map[string]bool{}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !strings.Contains(line, ":") {
			t.Errorf("entrada de allowlist mal formada (falta ':'): %q", line)
			continue
		}
		allow[line] = true
	}
	return allow
}

func TestAssetsMarkdownReferencesResolve(t *testing.T) {
	allow := readAllowlist(t)
	used := map[string]bool{}

	// set de todas las rutas (archivos y directorios) del embed
	tree := map[string]bool{}
	fs.WalkDir(assets.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		tree[p] = true
		return nil
	})

	var broken []string
	fs.WalkDir(assets.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(strings.ToLower(p), ".md") {
			return nil
		}
		raw, err := fs.ReadFile(assets.FS, p)
		if err != nil {
			return err
		}
		dir := path.Dir(p)
		// raíces de resolución: directorio propio + ancestros hasta la raíz
		roots := []string{dir}
		for base := dir; base != "." && base != "/"; {
			base = path.Dir(base)
			roots = append(roots, base)
			if base == "." {
				break
			}
		}
		for _, r := range extractRefs(string(raw)) {
			base := refKey(r.raw)
			if base == "" {
				continue
			}
			ok := false
			for _, root := range roots {
				if tree[path.Join(root, base)] {
					ok = true
					break
				}
			}
			if ok {
				continue
			}
			key := p + ":" + r.raw
			if allow[key] {
				used[key] = true
				continue
			}
			broken = append(broken, fmt.Sprintf("%s:%d -> %q no existe en el árbol embebido", p, r.line, r.raw))
		}
		return nil
	})

	for _, msg := range broken {
		t.Errorf("enlace roto: %s", msg)
	}
	for key := range allow {
		if !used[key] {
			t.Errorf("allowlist podrida: %q no matchea ninguna referencia (eliminela o corrija la referencia)", key)
		}
	}
}

// Ratchets de layout T24: nada de basura de build en el embed y toda skill
// con SKILL.md coherente con su directorio.
func TestAssetsLayout(t *testing.T) {
	reName := regexp.MustCompile(`(?m)^name:[ \t]*["']?([^"'#\r\n]+?)["']?[ \t]*$`)
	fs.WalkDir(assets.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		base := path.Base(p)
		if d.IsDir() {
			if base == "node_modules" || base == ".DS_Store" {
				t.Errorf("directorio prohibido en el embed: %s", p)
			}
			return nil
		}
		for _, bad := range []string{".log", ".tmp"} {
			if strings.HasSuffix(base, bad) {
				t.Errorf("archivo prohibido en el embed: %s", p)
			}
		}
		if strings.Contains(base, ".backup-") {
			t.Errorf("archivo de respaldo prohibido en el embed: %s", p)
		}
		if base != "SKILL.md" {
			return nil
		}
		// skill root = skills/<dir> o skills/contrib/<dir>
		dir := path.Dir(p)
		parts := strings.Split(dir, "/")
		if len(parts) < 2 || parts[0] != "skills" {
			t.Errorf("SKILL.md fuera de skills/: %s", p)
			return nil
		}
		if len(parts) >= 3 && parts[1] == "contrib" {
			if len(parts) != 3 {
				return nil // no es raíz de skill contrib
			}
		} else if len(parts) != 2 {
			return nil
		}
		want := parts[len(parts)-1]
		raw, err := fs.ReadFile(assets.FS, p)
		if err != nil {
			return err
		}
		m := reName.FindStringSubmatch(string(raw))
		if m == nil {
			t.Errorf("SKILL.md sin campo name: %s", p)
			return nil
		}
		if got := strings.TrimSpace(m[1]); got != want {
			t.Errorf("SKILL.md name %q != directorio %q: %s", got, want, p)
		}
		return nil
	})
}

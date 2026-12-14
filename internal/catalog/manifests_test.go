package catalog

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// manifestsRoot devuelve la raíz contra la que se resuelven los manifiestos.
// Por defecto es la raíz del repo; PERFECK_MANIFESTS_ROOT permite apuntar el
// test a un árbol alternativo (solo para depuración).
func manifestsRoot(t *testing.T) string {
	t.Helper()
	if r := os.Getenv("PERFECK_MANIFESTS_ROOT"); r != "" {
		return r
	}
	return "../.."
}

// loadManifestContract carga contracts/manifest.json y conserva solo las
// entradas numéricas (la descripción y otros campos de prosa se ignoran).
func loadManifestContract(t *testing.T) map[string]float64 {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(manifestsRoot(t), "contracts", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	contract := make(map[string]float64)
	for k, v := range m {
		if n, ok := v.(float64); ok {
			contract[k] = n
		}
	}
	return contract
}

// contractVersion lee el campo "version" de contracts/manifest.json: la
// única fuente de la versión del release. Todo manifiesto de plugin y la
// fórmula Homebrew se comparan contra este valor en lugar de un literal.
func contractVersion(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(manifestsRoot(t), "contracts", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	v, ok := m["version"].(string)
	if !ok || v == "" {
		t.Fatal("contracts/manifest.json: falta el campo \"version\" (string): es la única fuente de la versión del release")
	}
	return v
}

// pluginManifests descubre todo manifiesto plugin.json presente en un
// directorio de primer nivel de la raíz del repo (p. ej. .claude-plugin/,
// .antigravity-plugin/).
func pluginManifests(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(manifestsRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		p := filepath.Join(manifestsRoot(t), e.Name(), "plugin.json")
		if _, err := os.Stat(p); err == nil {
			found = append(found, p)
		}
	}
	return found
}

// jsonStrings recorre un documento JSON decodificado y devuelve cada valor string.
func jsonStrings(v any, out *[]string) {
	switch x := v.(type) {
	case string:
		*out = append(*out, x)
	case map[string]any:
		for _, vv := range x {
			jsonStrings(vv, out)
		}
	case []any:
		for _, vv := range x {
			jsonStrings(vv, out)
		}
	}
}

// countRegexp detecta afirmaciones de conteo en prosa: «34 agentes», «127 skills».
var countRegexp = regexp.MustCompile(`\b(\d+)\s+(agentes|agents|skills|reglas|rules|comandos|commands)\b`)

// TestPluginManifestsComponentPaths verifica S4/S3 para los manifiestos de
// plugin de la raíz: cada ruta declarada existe y ningún conteo en prosa se
// desvía de contracts/manifest.json.
func TestPluginManifestsComponentPaths(t *testing.T) {
	contract := loadManifestContract(t)
	manifests := pluginManifests(t)
	if len(manifests) == 0 {
		t.Fatal("no plugin manifest found at repo root")
	}
	for _, path := range manifests {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatalf("%s: invalid JSON: %v", path, err)
		}
		rel := func(p string) string { return strings.TrimPrefix(filepath.ToSlash(filepath.Clean(p)), "./") }

		// S3: ningún conteo en prosa que se desvíe del contrato. Un número
		// declarado solo es válido si el contrato respalda ese valor.
		var strs []string
		jsonStrings(doc, &strs)
		for _, s := range strs {
			for _, m := range countRegexp.FindAllStringSubmatch(s, -1) {
				n, err := strconv.Atoi(m[1])
				if err != nil {
					t.Fatalf("invalid count %q", m[1])
				}
				backed := false
				for _, v := range contract {
					if v == float64(n) {
						backed = true
						break
					}
				}
				if !backed {
					t.Errorf("%s: count claim %q is not backed by contracts/manifest.json", path, m[0])
				}
			}
		}

		switch filepath.Base(filepath.Dir(path)) {
		case ".claude-plugin":
			// S4: toda ruta declarada por el plugin de Claude existe en el embed.
			for _, key := range []string{"skills", "commands", "agents"} {
				entries, ok := doc[key]
				if !ok {
					continue
				}
				list, ok := entries.([]any)
				if !ok {
					t.Errorf("%s: %s: expected array of paths, got %T", path, key, entries)
					continue
				}
				for _, e := range list {
					p, ok := e.(string)
					if !ok {
						t.Errorf("%s: %s: non-string path %v", path, key, e)
						continue
					}
					if _, err := os.Stat(filepath.Join(manifestsRoot(t), rel(p))); err != nil {
						t.Errorf("%s: %s: declared path %q does not exist: %v", path, key, p, err)
					}
				}
			}
			agents, _ := doc["agents"].([]any)
			if len(agents) != int(contract["agents_claude"]) {
				t.Errorf("%s: declares %d agents, contract says %d", path, len(agents), int(contract["agents_claude"]))
			}
			if cmds, err := countTopLevelMd(manifestsRoot(t), "internal/assets/claude/commands"); err == nil {
				if cmds != int(contract["commands_claude"]) {
					t.Errorf("%s: embed has %d claude commands, contract says %d", path, cmds, int(contract["commands_claude"]))
				}
			}
		case ".antigravity-plugin":
			// S4: el loader de agy descubre componentes por convención
			// (agents/, rules/, mcp_config.json) dentro del directorio del
			// plugin; el manifiesto no declara rutas. Verificamos que las
			// copias del plugin coincidan con el embed (fuente única:
			// internal/assets/antigravity).
			syncDir(t, path, "agents", "antigravity/agents", int(contract["agents_antigravity"]), false)
			syncDir(t, path, "rules", "antigravity/rules", int(contract["rules_antigravity"]), true)
			syncFile(t, path, "mcp_config.json", filepath.Join("antigravity", "mcp_config.json"))
		}
	}
}

// syncDir compara .antigravity-plugin/<name>/ con internal/assets/<src>/.
// Con frontmatter=true ignora un bloque frontmatter inicial añadido en la
// copia del plugin (trigger: always_on).
func syncDir(t *testing.T, manifestPath, name, src string, want int, frontmatter bool) {
	t.Helper()
	root := manifestsRoot(t)
	pluginDir := filepath.Join(filepath.Dir(manifestPath), name)
	embedDir := filepath.Join(root, "internal", "assets", src)
	entries, err := os.ReadDir(pluginDir)
	if err != nil {
		t.Errorf("%s: plugin component dir %q is missing: %v", manifestPath, name, err)
		return
	}
	if len(entries) != want {
		t.Errorf("%s: %s/ has %d files, contract says %d", manifestPath, name, len(entries), want)
	}
	embedEntries, err := os.ReadDir(embedDir)
	if err != nil {
		t.Errorf("%s: embed dir %s is missing: %v", manifestPath, embedDir, err)
		return
	}
	if len(entries) != len(embedEntries) {
		t.Errorf("%s: %s/ has %d files, embed has %d", manifestPath, name, len(entries), len(embedEntries))
	}
	for _, e := range entries {
		if e.IsDir() {
			t.Errorf("%s: %s/%s: unexpected subdirectory", manifestPath, name, e.Name())
			continue
		}
		wantBytes, err := os.ReadFile(filepath.Join(embedDir, e.Name()))
		if err != nil {
			t.Errorf("%s: %s/%s has no counterpart in the embed: %v", manifestPath, name, e.Name(), err)
			continue
		}
		gotBytes, err := os.ReadFile(filepath.Join(pluginDir, e.Name()))
		if err != nil {
			t.Errorf("%s: %s/%s unreadable: %v", manifestPath, name, e.Name(), err)
			continue
		}
		got, want := gotBytes, wantBytes
		if frontmatter {
			got = stripFrontmatter(got)
		}
		if !bytes.Equal(bytes.TrimSpace(got), bytes.TrimSpace(want)) {
			t.Errorf("%s: %s/%s drifted from internal/assets/%s/%s", manifestPath, name, e.Name(), src, e.Name())
		}
	}
}

// syncFile compara un archivo suelto del plugin con su fuente en el embed.
func syncFile(t *testing.T, manifestPath, name, src string) {
	t.Helper()
	root := manifestsRoot(t)
	got, err := os.ReadFile(filepath.Join(filepath.Dir(manifestPath), name))
	if err != nil {
		t.Errorf("%s: plugin file %q is missing: %v", manifestPath, name, err)
		return
	}
	want, err := os.ReadFile(filepath.Join(root, "internal", "assets", filepath.FromSlash(src)))
	if err != nil {
		t.Errorf("%s: embed file %s is missing: %v", manifestPath, src, err)
		return
	}
	if !bytes.Equal(bytes.TrimSpace(got), bytes.TrimSpace(want)) {
		t.Errorf("%s: %s drifted from internal/assets/%s", manifestPath, name, src)
	}
}

// stripFrontmatter quita un bloque frontmatter inicial «--- ... ---».
func stripFrontmatter(b []byte) []byte {
	s := string(b)
	if !strings.HasPrefix(s, "---") {
		return b
	}
	rest := s[3:]
	if i := strings.Index(rest, "\n---"); i >= 0 {
		return []byte(rest[i+len("\n---")+1:])
	}
	return b
}

func countTopLevelMd(root, rel string) (int, error) {
	entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			n++
		}
	}
	return n, nil
}

// TestPluginManifestVersions verifica que cada manifiesto de plugin declare
// la misma versión que contracts/manifest.json (fuente única del release).
func TestPluginManifestVersions(t *testing.T) {
	want := contractVersion(t)
	for _, path := range pluginManifests(t) {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		v, _ := doc["version"].(string)
		if v != want {
			t.Errorf("%s: version %q, want %q (contracts/manifest.json)", path, v, want)
		}
	}
}

// TestClaudeMarketplaceVersion verifica que el plugin listado en
// marketplace.json declare la misma versión que contracts/manifest.json.
func TestClaudeMarketplaceVersion(t *testing.T) {
	want := contractVersion(t)
	path := filepath.Join(manifestsRoot(t), ".claude-plugin", "marketplace.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			t.Skip("no marketplace.json")
		}
		t.Fatal(err)
	}
	var doc struct {
		Plugins []struct {
			Version string `json:"version"`
		} `json:"plugins"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Plugins) == 0 {
		t.Skip("marketplace.json lists no plugins")
	}
	if doc.Plugins[0].Version != want {
		t.Errorf("%s: plugin version %q, want %q (contracts/manifest.json)", path, doc.Plugins[0].Version, want)
	}
}

// TestHomebrewFormulaVersion verifica que la fórmula Homebrew declare la
// misma versión que contracts/manifest.json.
func TestHomebrewFormulaVersion(t *testing.T) {
	want := contractVersion(t)
	path := filepath.Join(manifestsRoot(t), "packaging", "homebrew", "perfeckcode.rb")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`(?m)^\s*version\s+"([^"]+)"`)
	m := re.FindStringSubmatch(string(raw))
	if m == nil {
		t.Fatalf("%s: no se encontró el campo version", path)
	}
	if m[1] != want {
		t.Errorf("%s: formula version %q, want %q (contracts/manifest.json)", path, m[1], want)
	}
}

// TestOpenCodeV2PluginVersion verifica que el package.json del plugin UI de
// opencode v2 declare la misma versión que contracts/manifest.json.
func TestOpenCodeV2PluginVersion(t *testing.T) {
	want := contractVersion(t)
	path := filepath.Join(manifestsRoot(t), "internal", "assets", "opencode", "v2", "plugins", "perfeckcode", "package.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Version != want {
		t.Errorf("%s: package.json version %q, want %q (contracts/manifest.json)", path, doc.Version, want)
	}
}

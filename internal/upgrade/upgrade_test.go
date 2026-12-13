package upgrade

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// binarioFalso es el contenido canónico del "binario" de los artefactos
// de prueba (distingue un reemplazo exitoso del contenido anterior).
const binarioFalso = "BINARIO-NUEVO-v99\n"

// servidorFake publica una release estilo GitHub API con un artefacto y
// checksums.txt. firma registra qué endpoints se consultaron.
type servidorFake struct {
	URL     string
	srv     *httptest.Server
	firmas  []string
	tag     string
	assets  map[string][]byte // nombre -> bytes
	noSumas bool              // no publicar checksums.txt
	sumaMal bool              // checksums.txt con una suma equivocada
}

func nuevaRelease(tag string) *servidorFake {
	return &servidorFake{tag: tag, assets: map[string][]byte{}}
}

// conArtefacto arma el artefacto perfeckcode_<os>_<arch> con los
// miembros pedidos (mapa nombre->contenido) y su checksums.txt real.
func (s *servidorFake) conArtefacto(t *testing.T, goos, goarch string, miembros map[string][]byte) {
	t.Helper()
	nombre := AssetName(goos, goarch)
	var cuerpo []byte
	if goos == "windows" {
		cuerpo = zipDe(t, miembros)
	} else {
		cuerpo = tarGzDe(t, miembros)
	}
	hash := sha256.Sum256(cuerpo)
	s.assets[nombre] = cuerpo
	if !s.noSumas {
		suma := hex.EncodeToString(hash[:])
		if s.sumaMal {
			suma = strings.Repeat("ab", 32)
		}
		s.assets["checksums.txt"] = []byte(suma + "  " + nombre + "\n")
	}
}

func (s *servidorFake) start() *servidorFake {
	s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.firmas = append(s.firmas, r.URL.Path)
		switch {
		case strings.HasSuffix(r.URL.Path, "/releases/latest"):
			escribirJSON(w, r.Host, s.tag, s.assets, false)
		case strings.Contains(r.URL.Path, "/releases/tags/"):
			escribirJSON(w, r.Host, s.tag, s.assets, false)
		case strings.HasPrefix(r.URL.Path, "/download/"):
			nombre := strings.TrimPrefix(r.URL.Path, "/download/")
			cuerpo, ok := s.assets[nombre]
			if !ok {
				http.NotFound(w, r)
				return
			}
			w.Write(cuerpo)
		default:
			http.NotFound(w, r)
		}
	}))
	s.URL = s.srv.URL
	return s
}

// Close apaga el servidor fake (lo que cada test difiere con defer).
func (s *servidorFake) Close() { s.srv.Close() }

func escribirJSON(w http.ResponseWriter, host, tag string, assets map[string][]byte, draft bool) {
	type assetJSON struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	}
	type releaseJSON struct {
		TagName string      `json:"tag_name"`
		Draft   bool        `json:"draft"`
		Assets  []assetJSON `json:"assets"`
	}
	rel := releaseJSON{TagName: tag, Draft: draft}
	for nombre := range assets {
		rel.Assets = append(rel.Assets, assetJSON{Name: nombre, BrowserDownloadURL: fmt.Sprintf("http://%s/download/%s", host, nombre)})
	}
	// Orden estable para el listado (irrelevante para el código, más
	// simple de depurar).
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"tag_name":%q,"draft":%v,"assets":[`, tag, draft)
	for i, a := range rel.Assets {
		if i > 0 {
			w.Write([]byte(","))
		}
		fmt.Fprintf(w, `{"name":%q,"browser_download_url":%q}`, a.Name, a.BrowserDownloadURL)
	}
	w.Write([]byte("]}"))
}

// tarGzDe arma un artefacto tar.gz con los miembros pedidos.
func tarGzDe(t *testing.T, miembros map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for nombre, contenido := range miembros {
		hdr := &tar.Header{Name: nombre, Mode: 0o755, Size: int64(len(contenido)), ModTime: time.Time{}}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(contenido); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// zipDe arma un artefacto zip con los miembros pedidos.
func zipDe(t *testing.T, miembros map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for nombre, contenido := range miembros {
		f, err := zw.Create(nombre)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write(contenido); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// ejecutar corre Run con servidores fake y ejecutable inyectado; devuelve
// la salida por separado.
func ejecutar(t *testing.T, srv *servidorFake, modificar func(*Options)) error {
	t.Helper()
	var out, errb bytes.Buffer
	opts := Options{
		BaseURL: srv.URL,
		Current: "v0.1.0",
		ExePath: filepath.Join(t.TempDir(), "dir-exe", "perfeckcode"),
		Goos:    "linux",
		Goarch:  "amd64",
		Stdout:  &out,
		Stderr:  &errb,
	}
	// Crear el directorio del ejecutable falso con contenido viejo.
	if err := os.MkdirAll(filepath.Dir(opts.ExePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(opts.ExePath, []byte("BINARIO-VIEJO\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if modificar != nil {
		modificar(&opts)
	}
	err := Run(opts)
	if testing.Verbose() || err != nil {
		t.Logf("stdout=%q stderr=%q err=%v", out.String(), errb.String(), err)
	}
	return err
}

func TestAssetName(t *testing.T) {
	casos := []struct{ goos, goarch, esperado string }{
		{"windows", "amd64", "perfeckcode_windows_amd64.zip"},
		{"windows", "arm64", "perfeckcode_windows_arm64.zip"},
		{"linux", "amd64", "perfeckcode_linux_amd64.tar.gz"},
		{"linux", "arm64", "perfeckcode_linux_arm64.tar.gz"},
		{"darwin", "amd64", "perfeckcode_darwin_amd64.tar.gz"},
		{"darwin", "arm64", "perfeckcode_darwin_arm64.tar.gz"},
	}
	for _, tc := range casos {
		if got := AssetName(tc.goos, tc.goarch); got != tc.esperado {
			t.Errorf("AssetName(%s, %s) = %q, se esperaba %q", tc.goos, tc.goarch, got, tc.esperado)
		}
	}
}

func TestValidaMiembro(t *testing.T) {
	buenos := []string{"perfeckcode", "./perfeckcode", "README.md", "LICENSE"}
	for _, b := range buenos {
		if _, err := validaMiembro(b); err != nil {
			t.Errorf("validaMiembro(%q) rechazó y debía aceptar: %v", b, err)
		}
	}
	malos := []string{"../perfeckcode", "a/../perfeckcode", "..\\perfeckcode", "/etc/perfeckcode", "C:/perfeckcode.exe", "C:\\perfeckcode.exe", ""}
	for _, m := range malos {
		if _, err := validaMiembro(m); err == nil {
			t.Errorf("validaMiembro(%q) aceptó y debía rechazar", m)
		}
	}
	// Un miembro con subdirectorio no es una ruta peligrosa (esa capa
	// acepta), pero SÍ es un miembro ajeno: lo rechaza la extracción
	// ("miembro inesperado"), cubierto en TestRunRechazaZipMiembroAjeno.
	if limpio, err := validaMiembro("subdir/perfeckcode"); err != nil || limpio != "subdir/perfeckcode" {
		t.Errorf("validaMiembro(subdir/perfeckcode) = %q, %v", limpio, err)
	}
}

// TestRunCheckNoEscribe: --check informa versión actual y última y no
// crea NADA en el directorio del ejecutable.
func TestRunCheckNoEscribe(t *testing.T) {
	srv := nuevaRelease("v1.0.0").start()
	defer srv.Close()
	dir := t.TempDir()
	exe := filepath.Join(dir, "perfeckcode")
	var out bytes.Buffer
	err := Run(Options{
		BaseURL: srv.URL, Current: "v0.1.0", Check: true,
		ExePath: exe, Goos: "linux", Goarch: "amd64",
		Stdout: &out, Stderr: io.Discard,
	})
	if err != nil {
		t.Fatalf("check falló: %v", err)
	}
	salida := out.String()
	for _, fragmento := range []string{"Versión actual: v0.1.0", "Última publicación: v1.0.0", "Hay una versión más reciente"} {
		if !strings.Contains(salida, fragmento) {
			t.Errorf("stdout de --check no menciona %q:\n%s", fragmento, salida)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("--check escribió en el directorio del ejecutable: %v", entries)
	}
}

func TestRunCheckYaEsUltima(t *testing.T) {
	srv := nuevaRelease("v0.1.0").start()
	defer srv.Close()
	var out bytes.Buffer
	err := Run(Options{
		BaseURL: srv.URL, Current: "v0.1.0", Check: true,
		ExePath: filepath.Join(t.TempDir(), "perfeckcode"), Goos: "linux", Goarch: "amd64",
		Stdout: &out, Stderr: io.Discard,
	})
	if err != nil {
		t.Fatalf("check falló: %v", err)
	}
	if !strings.Contains(out.String(), "Ya tiene la versión más reciente (v0.1.0)") {
		t.Errorf("stdout sin el mensaje de al día:\n%s", out.String())
	}
}

func TestRunCheckDevInforma(t *testing.T) {
	srv := nuevaRelease("v1.0.0").start()
	defer srv.Close()
	var out bytes.Buffer
	err := Run(Options{
		BaseURL: srv.URL, Current: "dev", Check: true,
		ExePath: filepath.Join(t.TempDir(), "perfeckcode"), Goos: "linux", Goarch: "amd64",
		Stdout: &out, Stderr: io.Discard,
	})
	if err != nil {
		t.Fatalf("check falló: %v", err)
	}
	if !strings.Contains(out.String(), "La versión actual es \"dev\"") {
		t.Errorf("stdout sin la nota dev:\n%s", out.String())
	}
}

// TestRunDevExigeForce: con Version dev y sin --force, mensaje claro y
// ninguna escritura.
func TestRunDevExigeForce(t *testing.T) {
	srv := nuevaRelease("v1.0.0").start()
	defer srv.Close()
	dir := t.TempDir()
	exe := filepath.Join(dir, "perfeckcode")
	var out bytes.Buffer
	err := Run(Options{
		BaseURL: srv.URL, Current: "dev",
		ExePath: exe, Goos: "linux", Goarch: "amd64",
		Stdout: &out, Stderr: io.Discard,
	})
	if err == nil {
		t.Fatal("upgrade con versión dev y sin --force debía fallar")
	}
	if !strings.Contains(err.Error(), "dev") || !strings.Contains(err.Error(), "--force") {
		t.Errorf("error sin mensaje claro sobre dev/--force: %v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("upgrade dev sin --force escribió: %v", entries)
	}
}

func TestRunYaEsUltimaSinForce(t *testing.T) {
	srv := nuevaRelease("v0.1.0").start()
	defer srv.Close()
	dir := t.TempDir()
	exe := filepath.Join(dir, "perfeckcode")
	if err := os.WriteFile(exe, []byte("BINARIO-VIEJO\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err := Run(Options{
		BaseURL: srv.URL, Current: "v0.1.0",
		ExePath: exe, Goos: "linux", Goarch: "amd64",
		Stdout: &out, Stderr: io.Discard,
	})
	if err != nil {
		t.Fatalf("upgrade a la misma versión sin --force debía ser exit 0: %v", err)
	}
	if !strings.Contains(out.String(), "Ya tiene la versión más reciente (v0.1.0)") {
		t.Errorf("stdout sin el mensaje de al día:\n%s", out.String())
	}
	if got, _ := os.ReadFile(exe); string(got) != "BINARIO-VIEJO\n" {
		t.Errorf("el binario fue reemplazado sin --force: %q", got)
	}
}

func TestRunDegradarExigeForce(t *testing.T) {
	srv := nuevaRelease("v0.0.9").start()
	defer srv.Close()
	err := ejecutar(t, srv, nil)
	if err == nil {
		t.Fatal("degradar sin --force debía fallar")
	}
	if !strings.Contains(err.Error(), "más reciente") || !strings.Contains(err.Error(), "--force") {
		t.Errorf("error sin mensaje claro de degradación: %v", err)
	}
}

// TestRunPinTarget: --version vX.Y.Z consulta /releases/tags/<v> y usa
// el artefacto de esa release.
func TestRunPinTarget(t *testing.T) {
	rel := nuevaRelease("v0.9.0")
	rel.conArtefacto(t, "linux", "amd64", map[string][]byte{"perfeckcode": []byte(binarioFalso)})
	srv := rel.start()
	defer srv.Close()
	opts := func(o *Options) { o.Target = "v0.9.0"; o.Stdout = io.Discard }
	if err := ejecutar(t, srv, opts); err != nil {
		t.Fatalf("upgrade fijado a v0.9.0 falló: %v", err)
	}
	if !strings.Contains(strings.Join(srv.firmas, " "), "/releases/tags/v0.9.0") {
		t.Errorf("no se consultó /releases/tags/v0.9.0: consultas=%v", srv.firmas)
	}
}

// TestRunChecksumMismatch: el artefacto no coincide con checksums.txt:
// aborta nombrando AMBAS sumas y no extrae ni reemplaza.
func TestRunChecksumMismatch(t *testing.T) {
	rel := nuevaRelease("v1.0.0")
	rel.sumaMal = true
	rel.conArtefacto(t, "linux", "amd64", map[string][]byte{"perfeckcode": []byte(binarioFalso)})
	srv := rel.start()
	defer srv.Close()
	dir := t.TempDir()
	exe := filepath.Join(dir, "perfeckcode")
	if err := os.WriteFile(exe, []byte("BINARIO-VIEJO\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := Run(Options{
		BaseURL: srv.URL, Current: "v0.1.0",
		ExePath: exe, Goos: "linux", Goarch: "amd64",
		Stdout: io.Discard, Stderr: io.Discard,
	})
	if err == nil {
		t.Fatal("upgrade con sha256 disparejo debía abortar")
	}
	msg := err.Error()
	if !strings.Contains(msg, "descargado") || !strings.Contains(msg, "esperado") {
		t.Errorf("el error no nombra ambas sumas: %v", msg)
	}
	if !strings.Contains(msg, strings.Repeat("ab", 32)) {
		t.Errorf("el error no nombra la suma esperada de checksums.txt: %v", msg)
	}
	// Solo dos sumas hex de 64 dentro del mensaje: la falsa y la real.
	if got, _ := os.ReadFile(exe); string(got) != "BINARIO-VIEJO\n" {
		t.Errorf("el binario fue reemplazado a pesar del mismatch: %q", got)
	}
}

func TestRunSinChecksumsAborta(t *testing.T) {
	rel := nuevaRelease("v1.0.0")
	rel.noSumas = true
	rel.conArtefacto(t, "linux", "amd64", map[string][]byte{"perfeckcode": []byte(binarioFalso)})
	srv := rel.start()
	defer srv.Close()
	err := ejecutar(t, srv, func(o *Options) { o.Stdout = io.Discard })
	if err == nil || !strings.Contains(err.Error(), "checksums.txt") {
		t.Fatalf("sin checksums.txt debía abortar nombrándolo: %v", err)
	}
}

// TestRunRechazaTarTraversal: un miembro con ".." en el nombre se
// rechaza y nada se extrae.
func TestRunRechazaTarTraversal(t *testing.T) {
	srv := releaseConMiembroMalo(t, "linux", "../maligno.txt")
	defer srv.Close()
	err := ejecutar(t, srv, func(o *Options) { o.Stdout = io.Discard })
	if err == nil || !strings.Contains(err.Error(), "traversal") {
		t.Fatalf("tar con ../ debía rechazarse: %v", err)
	}
}

// TestRunRechazaRutaAbsolutaEnTar: miembro con ruta absoluta se rechaza.
func TestRunRechazaRutaAbsolutaEnTar(t *testing.T) {
	srv := releaseConMiembroMalo(t, "linux", "/etc/maligno.txt")
	defer srv.Close()
	err := ejecutar(t, srv, func(o *Options) { o.Stdout = io.Discard })
	if err == nil || !strings.Contains(err.Error(), "absoluta") {
		t.Fatalf("tar con ruta absoluta debía rechazarse: %v", err)
	}
}

// TestRunRechazaZipMiembroAjeno: un miembro fuera del binario esperado
// (y de los metadatos GoReleaser) se rechaza.
func TestRunRechazaZipMiembroAjeno(t *testing.T) {
	srv := releaseConMiembroMalo(t, "windows", "maligno.ps1")
	defer srv.Close()
	err := ejecutar(t, srv, func(o *Options) { o.Goos = "windows"; o.Stdout = io.Discard })
	if err == nil || !strings.Contains(err.Error(), "miembro inesperado") {
		t.Fatalf("zip con miembro ajeno debía rechazarse: %v", err)
	}
}

// TestRunRechazaZipTraversal: traversal también en el formato Windows.
func TestRunRechazaZipTraversal(t *testing.T) {
	srv := releaseConMiembroMalo(t, "windows", "..\\maligno.ps1")
	defer srv.Close()
	err := ejecutar(t, srv, func(o *Options) { o.Goos = "windows"; o.Stdout = io.Discard })
	if err == nil || !strings.Contains(err.Error(), "traversal") {
		t.Fatalf("zip con ..\\ debía rechazarse: %v", err)
	}
}

// releaseConMiembroMalo publica una release cuyo artefacto incluye, junto
// al binario legítimo, un miembro malicioso. El checksums.txt es correcto:
// lo que se prueba es la extracción.
func releaseConMiembroMalo(t *testing.T, goos, miembro string) *servidorFake {
	t.Helper()
	rel := nuevaRelease("v1.0.0")
	rel.conArtefacto(t, goos, "amd64", map[string][]byte{
		binarioNombre(goos): []byte(binarioFalso),
		miembro:             []byte("contenido-maligno"),
	})
	return rel.start()
}

// TestRunReemplazaConservaPreviaYPoda (formato tar, ruta POSIX): el
// reemplazo deja el binario nuevo, una copia .previous-<versión> con el
// contenido anterior y poda las copias excedentes (máximo 5, las viejas
// primero).
func TestRunReemplazaConservaPreviaYPoda(t *testing.T) {
	rel := nuevaRelease("v1.0.0")
	rel.conArtefacto(t, "linux", "amd64", map[string][]byte{"perfeckcode": []byte(binarioFalso)})
	srv := rel.start()
	defer srv.Close()
	dir := t.TempDir()
	exe := filepath.Join(dir, "perfeckcode")
	if err := os.WriteFile(exe, []byte("BINARIO-VIEJO\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	// 5 copias previas ya existentes: con la nueva son 6, se poda la más vieja.
	for i := 0; i < 5; i++ {
		nombre := fmt.Sprintf("perfeckcode.previous-v0.0.%d", i)
		if err := os.WriteFile(filepath.Join(dir, nombre), []byte("vieja"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	err := Run(Options{
		BaseURL: srv.URL, Current: "v0.1.0",
		ExePath: exe, Goos: "linux", Goarch: "amd64",
		Stdout: &out, Stderr: io.Discard,
	})
	if err != nil {
		t.Fatalf("upgrade falló: %v", err)
	}
	nuevo, err := os.ReadFile(exe)
	if err != nil || string(nuevo) != binarioFalso {
		t.Fatalf("el ejecutable no quedó con el binario nuevo: %q (%v)", nuevo, err)
	}
	previa := filepath.Join(dir, "perfeckcode.previous-v0.1.0")
	anterior, err := os.ReadFile(previa)
	if err != nil || string(anterior) != "BINARIO-VIEJO\n" {
		t.Fatalf("falta la copia .previous-v0.1.0 con el binario anterior: %q (%v)", anterior, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "perfeckcode.previous-v0.0.0")); !os.IsNotExist(err) {
		t.Fatalf("la copia más vieja debió podarse (stat: %v)", err)
	}
	// Retención: máximo 5 copias .previous-*.
	entries, _ := os.ReadDir(dir)
	quedan := 0
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "perfeckcode.previous-") {
			quedan++
		}
	}
	if quedan != DefaultRetention {
		t.Errorf("retención: quedan %d copias .previous-*, se esperaban %d", quedan, DefaultRetention)
	}
	if !strings.Contains(out.String(), "Podado: ") {
		t.Errorf("la poda debía informar lo eliminado:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "Actualizado a v1.0.0") {
		t.Errorf("falta el mensaje de éxito:\n%s", out.String())
	}
}

// TestRunReemplazaZipWindows (formato zip, ruta Windows): el mismo
// contrato con el artefacto de Windows.
func TestRunReemplazaZipWindows(t *testing.T) {
	rel := nuevaRelease("v1.0.0")
	rel.conArtefacto(t, "windows", "amd64", map[string][]byte{"perfeckcode.exe": []byte(binarioFalso)})
	srv := rel.start()
	defer srv.Close()
	dir := t.TempDir()
	exe := filepath.Join(dir, "perfeckcode.exe")
	if err := os.WriteFile(exe, []byte("BINARIO-VIEJO\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := Run(Options{
		BaseURL: srv.URL, Current: "v0.1.0",
		ExePath: exe, Goos: "windows", Goarch: "amd64",
		Stdout: io.Discard, Stderr: io.Discard,
	})
	if err != nil {
		t.Fatalf("upgrade Windows falló: %v", err)
	}
	if got, _ := os.ReadFile(exe); string(got) != binarioFalso {
		t.Fatalf("el ejecutable no quedó con el binario nuevo: %q", got)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "perfeckcode.exe.previous-v0.1.0")); string(got) != "BINARIO-VIEJO\n" {
		t.Fatal("falta la copia .previous-v0.1.0 con el binario anterior")
	}
	// El .old del baile de Windows no debe quedar tras un reemplazo limpio.
	if _, err := os.Stat(exe + ".old"); !os.IsNotExist(err) {
		t.Fatalf("quedó un .old tras el reemplazo (stat: %v)", err)
	}
}

// TestRunNoModificable: un destino no modificable produce el mensaje del
// gestor de paquetes (con los comandos exactos) y NO muta nada.
func TestRunNoModificable(t *testing.T) {
	rel := nuevaRelease("v1.0.0")
	rel.conArtefacto(t, "linux", "amd64", map[string][]byte{"perfeckcode": []byte(binarioFalso)})
	srv := rel.start()
	defer srv.Close()
	dir := t.TempDir()
	// El "directorio" del ejecutable es un archivo regular: crear el
	// temporal de prueba falla de forma determinista en todos los SO.
	archivo := filepath.Join(dir, "archivo")
	if err := os.WriteFile(archivo, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	err := Run(Options{
		BaseURL: srv.URL, Current: "v0.1.0",
		ExePath: filepath.Join(archivo, "perfeckcode"), Goos: "linux", Goarch: "amd64",
		Stdout: &out, Stderr: &errb,
	})
	if err == nil || !strings.Contains(err.Error(), "no es modificable") {
		t.Fatalf("se esperaba el error de ejecutable no modificable: %v", err)
	}
	stderr := errb.String()
	for _, fragmento := range []string{"brew upgrade perfeckcode", "install.sh", "No se escribió nada"} {
		if !strings.Contains(stderr, fragmento) {
			t.Errorf("stderr sin la remediation %q:\n%s", fragmento, stderr)
		}
	}
	// Ningún archivo nuevo junto al ejecutable ni copia .previous.
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 || entries[0].Name() != "archivo" {
		t.Fatalf("el destino no modificable mutó archivos: %v", entries)
	}
}

// TestRunForceReinstala: --force sobre la misma versión reemplaza igual.
func TestRunForceReinstala(t *testing.T) {
	rel := nuevaRelease("v0.1.0")
	rel.conArtefacto(t, "linux", "amd64", map[string][]byte{"perfeckcode": []byte(binarioFalso)})
	srv := rel.start()
	defer srv.Close()
	if err := ejecutar(t, srv, func(o *Options) {
		o.Current = "v0.1.0"
		o.Force = true
		o.Stdout = io.Discard
	}); err != nil {
		t.Fatalf("upgrade --force falló: %v", err)
	}
}

// TestRunForceDegradar: --force permite bajar a una versión anterior.
func TestRunForceDegradar(t *testing.T) {
	rel := nuevaRelease("v0.0.9")
	rel.conArtefacto(t, "linux", "amd64", map[string][]byte{"perfeckcode": []byte(binarioFalso)})
	srv := rel.start()
	defer srv.Close()
	if err := ejecutar(t, srv, func(o *Options) { o.Force = true; o.Stdout = io.Discard }); err != nil {
		t.Fatalf("degradar con --force falló: %v", err)
	}
}

// TestRunDevConForceReemplaza: versión dev + --force reemplaza el binario.
func TestRunDevConForceReemplaza(t *testing.T) {
	rel := nuevaRelease("v1.0.0")
	rel.conArtefacto(t, "linux", "amd64", map[string][]byte{"perfeckcode": []byte(binarioFalso)})
	srv := rel.start()
	defer srv.Close()
	if err := ejecutar(t, srv, func(o *Options) {
		o.Current = "dev"
		o.Force = true
		o.Stdout = io.Discard
	}); err != nil {
		t.Fatalf("upgrade dev --force falló: %v", err)
	}
}

// TestComparaVersiones cubre el orden semver que decide --check y --force.
func TestComparaVersiones(t *testing.T) {
	casos := []struct {
		a, b     string
		esperado int
	}{
		{"v0.1.0", "v0.1.0", 0},
		{"v0.1.0", "v0.2.0", -1},
		{"v1.10.0", "v1.9.0", 1},
		{"v1.0.0", "v1.0.0-rc1", 1},
		{"v0.1.0", "v1.0.0", -1},
	}
	for _, tc := range casos {
		got, err := comparaVersiones(tc.a, tc.b)
		if err != nil {
			t.Fatalf("comparaVersiones(%s, %s): %v", tc.a, tc.b, err)
		}
		if got != tc.esperado {
			t.Errorf("comparaVersiones(%s, %s) = %d, se esperaba %d", tc.a, tc.b, got, tc.esperado)
		}
	}
	if _, err := comparaVersiones("dev", "v1.0.0"); err == nil {
		t.Error("comparaVersiones(dev, ...) debía fallar")
	}
}

// TestReemplazaModoWindowsSobrePosix y el espejo: la estrategia de
// reemplazo sigue el goos inyectado, no el del host, así que ambas rutas
// son ejercitables en cualquier plataforma.
func TestReemplazaEstrategiaSegunGoosInyectado(t *testing.T) {
	for _, goos := range []string{"linux", "windows"} {
		dir := t.TempDir()
		exe := filepath.Join(dir, "perfeckcode")
		if err := os.WriteFile(exe, []byte("VIEJO"), 0o755); err != nil {
			t.Fatal(err)
		}
		nuevo := filepath.Join(dir, "nuevo")
		if err := os.WriteFile(nuevo, []byte(binarioFalso), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := reemplazar(exe, nuevo, "v0.1.0", goos, io.Discard); err != nil {
			t.Fatalf("reemplazar(goos=%s): %v", goos, err)
		}
		if got, _ := os.ReadFile(exe); string(got) != binarioFalso {
			t.Errorf("goos=%s: el ejecutable no quedó nuevo: %q", goos, got)
		}
		if got, _ := os.ReadFile(exe + ".previous-v0.1.0"); string(got) != "VIEJO" {
			t.Errorf("goos=%s: falta la copia previa: %q", goos, got)
		}
		if _, err := os.Stat(exe + ".old"); !os.IsNotExist(err) {
			t.Errorf("goos=%s: quedó un .old: %v", goos, err)
		}
	}
}

// TestSanitizarVersion: la copia previa usa la versión como nombre de
// archivo sin sorpresas de rutas.
func TestSanitizarVersion(t *testing.T) {
	casos := map[string]string{
		"v1.2.3":    "v1.2.3",
		"dev":       "dev",
		"":          "desconocida",
		"../v1.0.0": ".._v1.0.0",
		"v1/2":      "v1_2",
	}
	for entrada, esperado := range casos {
		if got := sanitizarVersion(entrada); got != esperado {
			t.Errorf("sanitizarVersion(%q) = %q, se esperaba %q", entrada, got, esperado)
		}
	}
}

// TestPrunePrevious unitario: conserva las keep más nuevas.
func TestPrunePrevious(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "perfeckcode")
	var viejas []string
	for i := 0; i < 7; i++ {
		ruta := filepath.Join(dir, fmt.Sprintf("perfeckcode.previous-v0.0.%d", i))
		if err := os.WriteFile(ruta, []byte("vieja"), 0o755); err != nil {
			t.Fatal(err)
		}
		// ModTime distinguible (mismo segundo es posible en ran rápido).
		viejas = append(viejas, ruta)
		st := time.Now().Add(time.Duration(i) * time.Minute)
		if err := os.Chtimes(ruta, st, st); err != nil {
			t.Fatal(err)
		}
	}
	removed, avisos, err := prunePrevious(dir, exe, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(avisos) != 0 {
		t.Errorf("avisos inesperados: %v", avisos)
	}
	// Se eliminan las 5 más viejas (v0.0.0..v0.0.4).
	if len(removed) != 5 {
		t.Fatalf("removed = %v, se esperaban 5", removed)
	}
	for i := 0; i < 5; i++ {
		ruta := filepath.Join(dir, fmt.Sprintf("perfeckcode.previous-v0.0.%d", i))
		if _, err := os.Stat(ruta); !os.IsNotExist(err) {
			t.Errorf("%s debió podarse (stat: %v)", ruta, err)
		}
	}
	for i := 5; i < 7; i++ {
		ruta := filepath.Join(dir, fmt.Sprintf("perfeckcode.previous-v0.0.%d", i))
		if _, err := os.Stat(ruta); err != nil {
			t.Errorf("%s debía sobrevivir: %v", ruta, err)
		}
	}
}

// TestBuscaSuma: parseo del checksums.txt de GoReleaser ("<hash>  <nombre>").
func TestBuscaSuma(t *testing.T) {
	hash := strings.Repeat("ab", 32)
	contenido := []byte(hash + "  perfeckcode_windows_amd64.zip\n" + strings.Repeat("cd", 32) + "  perfeckcode_linux_amd64.tar.gz\n")
	got, err := buscarSuma(contenido, "perfeckcode_linux_amd64.tar.gz")
	if err != nil {
		t.Fatal(err)
	}
	if got != strings.Repeat("cd", 32) {
		t.Errorf("buscarSuma = %q", got)
	}
	if _, err := buscarSuma(contenido, "perfeckcode_darwin_arm64.tar.gz"); err == nil {
		t.Error("un artefacto no listado debía abortar")
	}
}

// TestRunSinArtefactoParaElSO: release sin el asset del goos/goarch
// local: error claro con el nombre esperado.
func TestRunSinArtefactoParaElSO(t *testing.T) {
	rel := nuevaRelease("v1.0.0")
	rel.conArtefacto(t, "darwin", "arm64", map[string][]byte{"perfeckcode": []byte(binarioFalso)})
	srv := rel.start()
	defer srv.Close()
	err := ejecutar(t, srv, func(o *Options) { o.Stdout = io.Discard })
	if err == nil {
		t.Fatal("se esperaba error por artefacto ausente")
	}
	if !strings.Contains(err.Error(), AssetName("linux", "amd64")) {
		t.Errorf("el error no nombra el artefacto esperado: %v", err)
	}
}

// TestRunFormatoCorrupto: basura en vez de gzip se rechaza con error
// claro (y jamás se toca el ejecutable).
func TestRunFormatoCorrupto(t *testing.T) {
	rel := nuevaRelease("v1.0.0")
	rel.assets[AssetName("linux", "amd64")] = []byte("esto no es un tar.gz")
	hash := sha256.Sum256([]byte("esto no es un tar.gz"))
	rel.assets["checksums.txt"] = []byte(hex.EncodeToString(hash[:]) + "  " + AssetName("linux", "amd64") + "\n")
	srv := rel.start()
	defer srv.Close()
	err := ejecutar(t, srv, func(o *Options) { o.Stdout = io.Discard })
	if err == nil {
		t.Fatal("un artefacto corrupto debía rechazarse")
	}
}

// TestRunSinBinarioEnArtefacto: el artefacto válido pero sin el miembro
// del binario se rechaza.
func TestRunSinBinarioEnArtefacto(t *testing.T) {
	rel := nuevaRelease("v1.0.0")
	rel.conArtefacto(t, "linux", "amd64", map[string][]byte{"README.md": []byte("solo metadato")})
	srv := rel.start()
	defer srv.Close()
	err := ejecutar(t, srv, func(o *Options) { o.Stdout = io.Discard })
	if err == nil || !strings.Contains(err.Error(), "no contiene el binario") {
		t.Fatalf("artefacto sin binario debía rechazarse: %v", err)
	}
}

// TestExtractTarGzPermisos: el binario extraído queda ejecutable (0755),
// independiente del modo declarado en el artefacto.
func TestExtractTarGzPermisos(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("chmod 0755 no es observable en Windows")
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "perfeckcode")
	if err := os.WriteFile(exe, []byte("BINARIO-VIEJO\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Regenerar el artefacto con modo 0600 en el tar: la extracción
	// igual debe fijar 0755.
	rel := nuevaRelease("v1.0.0")
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	hdr := &tar.Header{Name: "perfeckcode", Mode: 0o600, Size: int64(len(binarioFalso)), ModTime: time.Time{}}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	tw.Write([]byte(binarioFalso))
	tw.Close()
	gz.Close()
	cuerpo := buf.Bytes()
	hash := sha256.Sum256(cuerpo)
	rel.assets[AssetName("linux", "amd64")] = cuerpo
	rel.assets["checksums.txt"] = []byte(hex.EncodeToString(hash[:]) + "  " + AssetName("linux", "amd64") + "\n")
	srv2 := rel.start()
	defer srv2.Close()
	if err := Run(Options{
		BaseURL: srv2.URL, Current: "v0.1.0",
		ExePath: exe, Goos: "linux", Goarch: "amd64",
		Stdout: io.Discard, Stderr: io.Discard,
	}); err != nil {
		t.Fatalf("upgrade falló: %v", err)
	}
	info, err := os.Stat(exe)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o755 {
		t.Errorf("permisos del binario reemplazado = %o, se esperaban 755", perm)
	}
}

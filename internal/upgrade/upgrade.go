// Paquete upgrade: auto-actualización del binario perfeckcode.
//
// Resuelve la última release publicada en GitHub, descarga el artefacto
// perfeckcode_<os>_<arch> (.tar.gz; .zip en Windows, el mismo naming que
// .goreleaser.yaml) junto a checksums.txt, verifica el sha256 ANTES de
// extraer, extrae únicamente el binario y reemplaza el ejecutable en
// ejecución de forma atómica. Solo stdlib: el proyecto es deliberadamente
// libre de dependencias.
//
// La base de la API de GitHub y el *http.Client son inyectables
// (Options.BaseURL / Options.Client) para que los tests nunca toquen la
// red; igual con Options.ExePath y Options.Goos/Goarch.
package upgrade

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// DefaultBaseURL es la API de GitHub del proyecto (repo canónico).
const DefaultBaseURL = "https://api.github.com/repos/tontojil/PerfeckCode"

// DefaultRetention es la retención de copias .previous-<versión>: la
// misma idea que usa el instalador para sus respaldos
// (installer.DefaultRetentionCount): a lo sumo 5 copias por ejecutable y
// se eliminan siempre las más viejas.
const DefaultRetention = 5

// ErrNoModificable marca el caso en que el ejecutable actual no se puede
// reemplazar (p. ej. instalado por un gestor de paquetes): se informa el
// comando exacto a usar en su lugar y NO se intenta ningún workaround.
var ErrNoModificable = errors.New("el ejecutable no es modificable")

// Release es el subconjunto de la respuesta de la API de GitHub que se usa.
type Release struct {
	TagName    string  `json:"tag_name"`
	Draft      bool    `json:"draft"`
	Prerelease bool    `json:"prerelease"`
	Assets     []Asset `json:"assets"`
}

// Asset es un artefacto de la release.
type Asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

// Options parametriza Run; los campos vacíos toman valores por defecto.
type Options struct {
	// BaseURL es la base de la API de GitHub; vacío usa DefaultBaseURL.
	BaseURL string
	// Client es el cliente HTTP; vacío usa uno con timeout generoso.
	Client *http.Client
	// Current es la versión actual (la que fija -ldflags en main).
	Current string
	// Target fija la versión destino (--version vX.Y.Z); vacío: la última.
	Target string
	// Force permite reinstalar la misma versión o degradar.
	Force bool
	// Check solo informa versión actual y última; no escribe nada.
	Check bool
	// ExePath es la ruta del ejecutable a reemplazar; vacío usa
	// os.Executable(). Inyectable para tests herméticos.
	ExePath string
	// Goos/Goarch seleccionan el artefacto y la estrategia de reemplazo;
	// vacíos usan runtime.GOOS/GOARCH. Inyectables para tests.
	Goos, Goarch   string
	Stdout, Stderr io.Writer
}

// Run ejecuta el flujo de upgrade. Los mensajes informativos van a
// opts.Stdout; los errores que Run devuelve los reporta el llamador
// (internal/app) como ERROR. --check jamás escribe en disco.
func Run(opts Options) error {
	if opts.BaseURL == "" {
		opts.BaseURL = DefaultBaseURL
	}
	if opts.Client == nil {
		opts.Client = &http.Client{Timeout: 5 * time.Minute}
	}
	if opts.Goos == "" {
		opts.Goos = runtime.GOOS
	}
	if opts.Goarch == "" {
		opts.Goarch = runtime.GOARCH
	}
	if opts.Stdout == nil {
		opts.Stdout = io.Discard
	}
	if opts.Stderr == nil {
		opts.Stderr = io.Discard
	}

	rel, err := fetchRelease(opts.Client, opts.BaseURL, opts.Target)
	if err != nil {
		return err
	}
	etiqueta := "Última publicación"
	if opts.Target != "" {
		etiqueta = "Publicación destino"
	}
	fmt.Fprintf(opts.Stdout, "Versión actual: %s\n", versionLegible(opts.Current))
	fmt.Fprintf(opts.Stdout, "%s: %s\n", etiqueta, rel.TagName)

	esDev := versionEsDev(opts.Current)

	if opts.Check {
		// Solo informar: ninguna escritura más allá de este punto.
		switch {
		case esDev:
			fmt.Fprintln(opts.Stdout, "La versión actual es \"dev\": binario compilado desde el código fuente sin versión publicada; no es comparable con las releases.")
		default:
			cmp, err := comparaVersiones(opts.Current, rel.TagName)
			if err != nil {
				return err
			}
			if cmp >= 0 {
				fmt.Fprintf(opts.Stdout, "Ya tiene la versión más reciente (%s).\n", rel.TagName)
			} else {
				fmt.Fprintf(opts.Stdout, "Hay una versión más reciente: ejecute perfeckcode upgrade para actualizar.\n")
			}
		}
		return nil
	}

	if esDev && !opts.Force {
		return fmt.Errorf("la versión actual es \"dev\" (compilada sin -ldflags, no comparable con las releases); use --force para reemplazarla de todas formas")
	}
	if !esDev {
		cmp, err := comparaVersiones(opts.Current, rel.TagName)
		if err != nil {
			return err
		}
		if cmp == 0 && !opts.Force {
			fmt.Fprintf(opts.Stdout, "Ya tiene la versión más reciente (%s). Use --force para reinstalar.\n", rel.TagName)
			return nil
		}
		if cmp > 0 && !opts.Force {
			return fmt.Errorf("la versión instalada (%s) es más reciente que la publicación destino (%s); use --force para degradar", opts.Current, rel.TagName)
		}
	}

	nombre := AssetName(opts.Goos, opts.Goarch)
	asset, err := buscarAsset(rel, nombre, opts.Goos, opts.Goarch)
	if err != nil {
		return err
	}

	dir, err := os.MkdirTemp("", "perfeckcode-upgrade-")
	if err != nil {
		return fmt.Errorf("crear directorio temporal: %w", err)
	}
	defer os.RemoveAll(dir)

	// Descargar el artefacto y checksums.txt; verificar el sha256 ANTES
	// de extraer: abortar nombrando ambas sumas si no coinciden.
	archivo := filepath.Join(dir, nombre)
	hash, err := descargarYHash(opts.Client, archivo, asset.URL)
	if err != nil {
		return err
	}
	sumasURL, err := urlChecksums(rel)
	if err != nil {
		return err
	}
	sumas, err := descargarBytes(opts.Client, sumasURL)
	if err != nil {
		return err
	}
	esperado, err := buscarSuma(sumas, nombre)
	if err != nil {
		return err
	}
	if !strings.EqualFold(hash, esperado) {
		return fmt.Errorf("verificación sha256 fallida para %s: descargado %s, esperado %s (checksums.txt)", nombre, hash, esperado)
	}
	fmt.Fprintf(opts.Stdout, "Verificado: %s coincide con checksums.txt (sha256 %s).\n", nombre, esperado)

	binTmp, err := extractArchive(archivo, opts.Goos, dir)
	if err != nil {
		return err
	}

	exe := opts.ExePath
	if exe == "" {
		exe, err = os.Executable()
		if err != nil {
			return fmt.Errorf("resolver el ejecutable en ejecución: %w", err)
		}
	}
	if err := reemplazar(exe, binTmp, opts.Current, opts.Goos, opts.Stdout); err != nil {
		if errors.Is(err, ErrNoModificable) {
			fmt.Fprint(opts.Stderr, mensajeGestorPaquetes(exe))
			return fmt.Errorf("el ejecutable no es modificable; no se escribió nada")
		}
		return err
	}
	fmt.Fprintf(opts.Stdout, "Actualizado a %s. Ejecute perfeckcode version para confirmar.\n", rel.TagName)
	return nil
}

// versionLegible muestra "dev" como tal y las versiones tal cual.
func versionLegible(v string) string {
	if versionEsDev(v) {
		return "dev"
	}
	return v
}

func versionEsDev(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "dev", "":
		return true
	}
	return false
}

// fetchRelease consulta la release: la última publicada (/releases/latest)
// o la fijada (/releases/tags/<target>).
func fetchRelease(client *http.Client, baseURL, target string) (*Release, error) {
	endpoint := baseURL + "/releases/latest"
	if target != "" {
		endpoint = baseURL + "/releases/tags/" + url.PathEscape(target)
	}
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("preparar consulta a %s: %w", endpoint, err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "perfeckcode-upgrade")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("consultar la release en %s: %w", endpoint, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("no hay release publicada en %s (¿el repositorio ya publicó artefactos con GoReleaser?)", endpoint)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("la API respondió %s para %s", resp.Status, endpoint)
	}
	var rel Release
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, fmt.Errorf("decodificar la release de %s: %w", endpoint, err)
	}
	if rel.TagName == "" {
		return nil, fmt.Errorf("la respuesta de %s no incluye tag_name", endpoint)
	}
	if rel.Draft {
		return nil, fmt.Errorf("la release %s es un borrador (draft), no está publicada", rel.TagName)
	}
	return &rel, nil
}

// comparaVersiones compara versiones del estilo vX.Y.Z: -1 si a < b,
// 0 si iguales, 1 si a > b. Tolerante a sufijo tras el tercer número
// (v1.2.3-rc1 compara por su parte numérica).
func comparaVersiones(a, b string) (int, error) {
	pa, sa, err := parseVersion(a)
	if err != nil {
		return 0, fmt.Errorf("versión actual ilegible: %w", err)
	}
	pb, sb, err := parseVersion(b)
	if err != nil {
		return 0, fmt.Errorf("versión destino ilegible: %w", err)
	}
	for i := range pa {
		switch {
		case pa[i] < pb[i]:
			return -1, nil
		case pa[i] > pb[i]:
			return 1, nil
		}
	}
	// Números iguales: la versión sin sufijo (release final) es mayor
	// que la con sufijo (v1.0.0-rc1).
	switch {
	case !sa && sb:
		return 1, nil
	case sa && !sb:
		return -1, nil
	}
	return 0, nil
}

// parseVersion devuelve (números, conSufijo, error): conSufijo marca una
// versión con sufijo tras el tercer número (v1.0.0-rc1).
func parseVersion(v string) ([3]int, bool, error) {
	var out [3]int
	s := strings.TrimPrefix(strings.TrimSpace(v), "v")
	parts := strings.SplitN(s, ".", 3)
	if len(parts) != 3 {
		return out, false, fmt.Errorf("%q no tiene la forma X.Y.Z", v)
	}
	conSufijo := false
	for i, p := range parts {
		// Sufijo (v1.2.3-rc1): comparar solo la parte numérica.
		if i == 2 {
			if c := strings.IndexAny(p, "-+"); c >= 0 {
				p = p[:c]
				conSufijo = true
			}
		}
		n, err := fmt.Sscanf(p, "%d", &out[i])
		if err != nil || n != 1 {
			return out, false, fmt.Errorf("componente %q de %q no es numérico", p, v)
		}
	}
	return out, conSufijo, nil
}

// AssetName devuelve el nombre del artefacto para goos/goarch según el
// naming de .goreleaser.yaml: perfeckcode_<os>_<arch>.tar.gz, .zip en Windows.
func AssetName(goos, goarch string) string {
	ext := "tar.gz"
	if goos == "windows" {
		ext = "zip"
	}
	return fmt.Sprintf("perfeckcode_%s_%s.%s", goos, goarch, ext)
}

// binarioNombre es el miembro del artefacto que se extrae.
func binarioNombre(goos string) string {
	if goos == "windows" {
		return "perfeckcode.exe"
	}
	return "perfeckcode"
}

func buscarAsset(rel *Release, nombre, goos, goarch string) (Asset, error) {
	for _, a := range rel.Assets {
		if a.Name == nombre {
			if a.URL == "" {
				return a, fmt.Errorf("el asset %s de la release %s no tiene URL de descarga", nombre, rel.TagName)
			}
			return a, nil
		}
	}
	return Asset{}, fmt.Errorf("la release %s no incluye un artefacto para %s/%s (se esperaba %s)", rel.TagName, goos, goarch, nombre)
}

// urlChecksums devuelve la URL del asset checksums.txt de la release.
// Sin checksums.txt no hay verificación posible: se aborta.
func urlChecksums(rel *Release) (string, error) {
	for _, a := range rel.Assets {
		if a.Name == "checksums.txt" {
			if a.URL == "" {
				return "", fmt.Errorf("el asset checksums.txt de la release %s no tiene URL de descarga", rel.TagName)
			}
			return a.URL, nil
		}
	}
	return "", fmt.Errorf("la release %s no incluye checksums.txt; no se puede verificar el artefacto y se aborta", rel.TagName)
}

// descargarYHash descarga url a destino y devuelve el sha256 hexadecimal
// de los bytes escritos.
func descargarYHash(client *http.Client, destino, url string) (string, error) {
	f, err := os.Create(destino)
	if err != nil {
		return "", fmt.Errorf("crear %s: %w", destino, err)
	}
	hash := sha256.New()
	n, err := descargarA(client, url, io.MultiWriter(f, hash))
	closeErr := f.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", fmt.Errorf("cerrar %s: %w", destino, closeErr)
	}
	if n == 0 {
		return "", fmt.Errorf("la descarga de %s llegó vacía", url)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func descargarBytes(client *http.Client, url string) ([]byte, error) {
	var buf strings.Builder
	if _, err := descargarA(client, url, &buf); err != nil {
		return nil, err
	}
	return []byte(buf.String()), nil
}

// descargarA hace GET de url y copia el cuerpo en w; error si la
// respuesta no es 200.
func descargarA(client *http.Client, urlDestino string, w io.Writer) (int64, error) {
	req, err := http.NewRequest(http.MethodGet, urlDestino, nil)
	if err != nil {
		return 0, fmt.Errorf("preparar descarga de %s: %w", urlDestino, err)
	}
	req.Header.Set("User-Agent", "perfeckcode-upgrade")
	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("descargar %s: %w", urlDestino, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("la descarga de %s respondió %s", urlDestino, resp.Status)
	}
	n, err := io.Copy(w, resp.Body)
	if err != nil {
		return n, fmt.Errorf("descargar %s: %w", urlDestino, err)
	}
	return n, nil
}

// buscarSuma extrae el hash esperado de checksums.txt (formato estándar
// de GoReleaser: "<sha256>  <nombre>", dos espacios). Aborta si el
// artefacto no está listado.
func buscarSuma(sumas []byte, nombre string) (string, error) {
	for _, linea := range strings.Split(string(sumas), "\n") {
		linea = strings.TrimSpace(linea)
		if linea == "" {
			continue
		}
		hash, resto, ok := strings.Cut(linea, " ")
		if !ok {
			continue
		}
		if strings.TrimSpace(resto) == nombre && len(hash) == 64 && esHex(hash) {
			return strings.ToLower(hash), nil
		}
	}
	return "", fmt.Errorf("checksums.txt no lista el artefacto %s; no se puede verificar y se aborta", nombre)
}

func esHex(s string) bool {
	_, err := hex.DecodeString(s)
	return err == nil
}

// mensajeGestorPaquetes es la remediation cuando el ejecutable no es
// modificable: el comando exacto a usar en su lugar, sin workaround.
func mensajeGestorPaquetes(exe string) string {
	return fmt.Sprintf(
		"No se puede reemplazar %s: el archivo o su directorio no son modificables\n"+
			"(típico cuando el binario lo instaló un gestor de paquetes o Homebrew).\n"+
			"No se escribió nada. Actualice por la vía del gestor correspondiente:\n"+
			"  - Si lo instaló con Homebrew:   brew upgrade perfeckcode\n"+
			"  - Si lo instaló con el script del repositorio: ejecute de nuevo\n"+
			"    ./install.sh (macOS/Linux) o install.ps1 (Windows) desde una copia\n"+
			"    actualizada del repositorio.\n",
		exe)
}

// reemplazar instala el binario nuevo en la ruta del ejecutable, de forma
// atómica y conservando una copia del anterior:
//
//  1. prueba de escritura en el directorio destino (falla => ErrNoModificable);
//  2. copia del binario actual a <exe>.previous-<versión>;
//  3. escritura del nuevo junto al destino en un temporal, con fsync;
//  4. rename. En POSIX rename sobre el binario en ejecución es seguro;
//     en Windows no se puede sobrescribir un ejecutable en marcha: se
//     renombra el actual a <exe>.old, entra el nuevo y el .old se borra
//     best-effort ahora y en la siguiente ejecución (el binario en marcha
//     no se puede eliminar hasta que el proceso termina);
//  5. poda de copias .previous-* con retención DefaultRetention.
func reemplazar(exe, nuevo, versionAnterior, goos string, stdout io.Writer) error {
	dir := filepath.Dir(exe)

	// Prueba de escritura: crear y borrar un temporal en el directorio.
	probe, err := os.CreateTemp(dir, ".perfeckcode-upgrade-")
	if err != nil {
		return fmt.Errorf("%w (%s): %v", ErrNoModificable, dir, err)
	}
	probe.Close()
	os.Remove(probe.Name())

	prev := exe + ".previous-" + sanitizarVersion(versionAnterior)
	if err := copiarArchivo(exe, prev); err != nil {
		return fmt.Errorf("copiar el binario actual a %s: %w", prev, err)
	}

	staging, err := os.CreateTemp(dir, ".perfeckcode-upgrade-new-")
	if err != nil {
		return fmt.Errorf("crear temporal junto a %s: %w", exe, err)
	}
	stagingPath := staging.Name()
	if err := copiarA(staging, nuevo); err != nil {
		return err
	}
	if err := os.Chmod(stagingPath, 0o755); err != nil {
		staging.Close()
		return fmt.Errorf("dar permisos de ejecución al nuevo binario: %w", err)
	}
	if err := staging.Sync(); err != nil {
		staging.Close()
		return fmt.Errorf("sincronizar el nuevo binario a disco: %w", err)
	}
	if err := staging.Close(); err != nil {
		return fmt.Errorf("cerrar el nuevo binario: %w", err)
	}

	if goos == "windows" {
		old := exe + ".old"
		// De una actualización anterior: best effort; si sigue en uso
		// (otro proceso) la conversión de abajo abortará con error claro.
		os.Remove(old)
		if rerr := os.Rename(exe, old); rerr != nil {
			return fmt.Errorf("mover el binario actual a %s (Windows no permite sobrescribir un ejecutable en ejecución): %w", old, rerr)
		}
		if rerr := os.Rename(stagingPath, exe); rerr != nil {
			// Rollback: devolver el binario actual a su sitio.
			_ = os.Rename(old, exe)
			return fmt.Errorf("mover el binario nuevo a %s: %w", exe, rerr)
		}
		// Mientras el proceso anterior vive no se puede borrar; la
		// siguiente ejecución de upgrade vuelve a intentarlo (líneas de arriba).
		os.Remove(old)
	} else {
		if rerr := os.Rename(stagingPath, exe); rerr != nil {
			return fmt.Errorf("reemplazar %s: %w", exe, rerr)
		}
	}
	fsyncDir(dir)

	removed, avisos, err := prunePrevious(dir, exe, DefaultRetention)
	if err != nil {
		// La actualización YA ocurrió: la poda fallida no la revierte,
		// pero se reporta en vez de imprimir un éxito liso y llano.
		return fmt.Errorf("el binario quedó actualizado en %s, pero falló la poda de copias .previous-*: %w", exe, err)
	}
	for _, r := range removed {
		fmt.Fprintf(stdout, "Podado: %s\n", r)
	}
	for _, a := range avisos {
		fmt.Fprintf(stdout, "AVISO: %s\n", a)
	}
	return nil
}

// sanitizarVersion hace segura la versión como componente de nombre de
// archivo (.previous-<versión>).
func sanitizarVersion(v string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(v) {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "desconocida"
	}
	return b.String()
}

// copiarA copia el archivo ruta al writer w ya abierto y sincroniza.
func copiarA(w *os.File, ruta string) error {
	src, err := os.Open(ruta)
	if err != nil {
		return fmt.Errorf("abrir %s: %w", ruta, err)
	}
	defer src.Close()
	if _, err := io.Copy(w, src); err != nil {
		return fmt.Errorf("copiar %s: %w", ruta, err)
	}
	return nil
}

// copiarArchivo copia ruta a destino con fsync (para la copia .previous).
func copiarArchivo(ruta, destino string) error {
	src, err := os.Open(ruta)
	if err != nil {
		return fmt.Errorf("abrir %s: %w", ruta, err)
	}
	defer src.Close()
	dst, err := os.OpenFile(destino, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o755)
	if err != nil {
		return fmt.Errorf("crear %s: %w", destino, err)
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		return fmt.Errorf("copiar a %s: %w", destino, err)
	}
	if err := dst.Sync(); err != nil {
		dst.Close()
		return fmt.Errorf("sincronizar %s: %w", destino, err)
	}
	return dst.Close()
}

// fsyncDir sincroniza el directorio para que el rename quede en disco
// (POSIX). Best effort: en Windows no aplica y el error se ignora.
func fsyncDir(dir string) {
	f, err := os.Open(dir)
	if err != nil {
		return
	}
	defer f.Close()
	_ = f.Sync()
}

// prunePrevious poda las copias .previous-<versión> junto al ejecutable:
// conserva a lo sumo keep (se eliminan siempre las más viejas), la misma
// idea de retención del instalador. Devuelve las rutas eliminadas y
// avisos por copia que no se pudo eliminar.
func prunePrevious(dir, exe string, keep int) (removed, avisos []string, err error) {
	if keep < 0 {
		return nil, nil, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("listar %s: %w", dir, err)
	}
	prefijo := filepath.Base(exe) + ".previous-"
	type copia struct {
		ruta string
		mod  time.Time
	}
	var copias []copia
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), prefijo) {
			continue
		}
		ruta := filepath.Join(dir, e.Name())
		info, ierr := e.Info()
		if ierr != nil {
			avisos = append(avisos, fmt.Sprintf("poda: no se pudo leer %s: %v", ruta, ierr))
			continue
		}
		copias = append(copias, copia{ruta: ruta, mod: info.ModTime()})
	}
	if len(copias) <= keep {
		return nil, avisos, nil
	}
	sort.Slice(copias, func(i, j int) bool {
		if !copias[i].mod.Equal(copias[j].mod) {
			return copias[i].mod.Before(copias[j].mod)
		}
		return copias[i].ruta < copias[j].ruta
	})
	for _, c := range copias[:len(copias)-keep] {
		if rerr := os.Remove(c.ruta); rerr != nil {
			avisos = append(avisos, fmt.Sprintf("poda: no se pudo eliminar %s: %v", c.ruta, rerr))
			continue
		}
		removed = append(removed, c.ruta)
	}
	return removed, avisos, nil
}

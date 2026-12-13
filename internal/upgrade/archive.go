// Extracción del artefacto de la release: únicamente el binario.
//
// Reglas de seguridad:
//   - el nombre de cada miembro se valida ANTES de usarse: se rechaza
//     cualquier ruta absoluta (incluido Windows con letra de unidad) o
//     con ".." (traversal);
//   - se rechaza cualquier miembro fuera del binario esperado, salvo
//     README.md y LICENSE (metadatos que GoReleaser embebe en cada
//     artefacto, ver .goreleaser.yaml), que se omiten sin extraer;
//   - el binario sale con permisos de ejecución 0755.
package upgrade

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// extractArchive extrae SOLO el binario del artefacto a destDir y
// devuelve la ruta del binario extraído (formato según goos).
func extractArchive(archivo, goos, destDir string) (string, error) {
	if goos == "windows" {
		return extractZip(archivo, goos, destDir)
	}
	return extractTarGz(archivo, goos, destDir)
}

// validaMiembro valida el nombre de un miembro del archivo y devuelve el
// nombre limpio en forma slash. Rechaza rutas absolutas y traversal.
func validaMiembro(nombre string) (string, error) {
	s := strings.ReplaceAll(nombre, "\\", "/")
	if s == "" {
		return "", fmt.Errorf("miembro con nombre vacío rechazado")
	}
	limpio := path.Clean(strings.TrimPrefix(s, "./"))
	if limpio == ".." || strings.HasPrefix(limpio, "../") || strings.Contains(s, "/../") {
		return "", fmt.Errorf("miembro con ruta de traversal (\"..\") rechazado: %q", nombre)
	}
	if strings.HasPrefix(s, "/") || (len(s) >= 2 && s[1] == ':') {
		return "", fmt.Errorf("miembro con ruta absoluta rechazado: %q", nombre)
	}
	return limpio, nil
}

// esMetadato son los extras que GoReleaser embebe en cada artefacto
// (files: README.md, LICENSE en .goreleaser.yaml). Se omiten sin extraer;
// cualquier otro miembro ajeno al binario se rechaza.
func esMetadato(nombre string) bool {
	return nombre == "README.md" || nombre == "LICENSE"
}

func extractTarGz(archivo, goos, destDir string) (string, error) {
	f, err := os.Open(archivo)
	if err != nil {
		return "", fmt.Errorf("abrir el artefacto %s: %w", archivo, err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return "", fmt.Errorf("el artefacto %s no es gzip válido: %w", archivo, err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	binario := binarioNombre(goos)
	var extraido string
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("leer el artefacto %s: %w", archivo, err)
		}
		nombre, err := validaMiembro(hdr.Name)
		if err != nil {
			return "", err
		}
		if esMetadato(nombre) {
			continue
		}
		if nombre != binario {
			return "", fmt.Errorf("el artefacto contiene un miembro inesperado: %q (se esperaba únicamente %s)", hdr.Name, binario)
		}
		if hdr.Typeflag != tar.TypeReg {
			return "", fmt.Errorf("el binario %q no es un archivo regular en el artefacto", hdr.Name)
		}
		destino := filepath.Join(destDir, filepath.Base(nombre))
		n, err := copiarMiembro(destino, tr)
		if err != nil {
			return "", err
		}
		if n != hdr.Size {
			return "", fmt.Errorf("el miembro %q del artefacto está corrupto: %d bytes declarados, %d leídos", hdr.Name, hdr.Size, n)
		}
		extraido = destino
	}
	if extraido == "" {
		return "", fmt.Errorf("el artefacto %s no contiene el binario %s", archivo, binario)
	}
	return extraido, nil
}

func extractZip(archivo, goos, destDir string) (string, error) {
	zr, err := zip.OpenReader(archivo)
	if err != nil {
		return "", fmt.Errorf("abrir el artefacto %s: %w", archivo, err)
	}
	defer zr.Close()
	binario := binarioNombre(goos)
	var extraido string
	for _, f := range zr.File {
		nombre, err := validaMiembro(f.Name)
		if err != nil {
			return "", err
		}
		if esMetadato(nombre) {
			continue
		}
		if nombre != binario {
			return "", fmt.Errorf("el artefacto contiene un miembro inesperado: %q (se esperaba únicamente %s)", f.Name, binario)
		}
		if f.FileInfo().IsDir() {
			return "", fmt.Errorf("el binario %q no es un archivo regular en el artefacto", f.Name)
		}
		rc, err := f.Open()
		if err != nil {
			return "", fmt.Errorf("abrir el miembro %q del artefacto: %w", f.Name, err)
		}
		destino := filepath.Join(destDir, filepath.Base(nombre))
		n, err := copiarMiembro(destino, rc)
		rc.Close()
		if err != nil {
			return "", err
		}
		if uint64(n) != f.UncompressedSize64 {
			return "", fmt.Errorf("el miembro %q del artefacto está corrupto: %d bytes declarados, %d leídos", f.Name, f.UncompressedSize64, n)
		}
		extraido = destino
	}
	if extraido == "" {
		return "", fmt.Errorf("el artefacto %s no contiene el binario %s", archivo, binario)
	}
	return extraido, nil
}

// copiarMiembro escribe el miembro en destino con permisos 0755
// (independientes del modo que traiga el artefacto) y devuelve los bytes
// escritos.
func copiarMiembro(destino string, r io.Reader) (int64, error) {
	out, err := os.OpenFile(destino, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o755)
	if err != nil {
		return 0, fmt.Errorf("crear %s: %w", destino, err)
	}
	n, err := io.Copy(out, r)
	closeErr := out.Close()
	if err != nil {
		return n, fmt.Errorf("extraer %s: %w", destino, err)
	}
	if closeErr != nil {
		return n, fmt.Errorf("cerrar %s: %w", destino, closeErr)
	}
	if err := os.Chmod(destino, 0o755); err != nil {
		return n, fmt.Errorf("dar permisos de ejecución a %s: %w", destino, err)
	}
	return n, nil
}

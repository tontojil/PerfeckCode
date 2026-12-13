// Paquete installer: instala el catálogo (catalog) respaldando lo previo.
//
// Paridad con install.ps1/install.sh: cada destino existente se mueve a
// <destino>.backup-<marca> antes de copiar, y settings.json nunca se
// sobrescribe (solo se crea desde la plantilla si no existe).
package installer

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tontojil/perfeckcode/internal/catalog"
)

// Options resuelve dónde se instala. Home vacío usa el home del usuario;
// OpenCodeDir vacío usa $XDG_CONFIG_HOME/opencode o ~/.config/opencode.
type Options struct {
	Home        string
	OpenCodeDir string
	Now         time.Time // inyectable para tests
}

// Resolve devuelve Home y OpenCodeDir efectivos.
func (o Options) Resolve() (string, string, error) {
	home := o.Home
	if home == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			return "", "", err
		}
		home = h
	}
	oc := o.OpenCodeDir
	if oc == "" {
		if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
			oc = filepath.Join(xdg, "opencode")
		} else {
			oc = filepath.Join(home, ".config", "opencode")
		}
	}
	return home, oc, nil
}

// TargetAbs resuelve la ruta absoluta de un componente.
func TargetAbs(c catalog.Component, home, openCodeDir string) string {
	if c.OpenCode {
		return filepath.Join(openCodeDir, filepath.FromSlash(c.Target))
	}
	return filepath.Join(home, filepath.FromSlash(c.Target))
}

func stamp(t time.Time) string { return t.Format("20060102-150405") }

// uniqueBackup devuelve un nombre de respaldo libre para destino.
func uniqueBackup(destino, sufijo string, t time.Time) string {
	bk := destino + "." + sufijo + "-" + stamp(t)
	for i := 1; ; i++ {
		if _, err := os.Lstat(bk); os.IsNotExist(err) {
			return bk
		}
		bk = fmt.Sprintf("%s.%s-%s-%d", destino, sufijo, stamp(t), i)
	}
}

// backup mueve destino a su respaldo. Devuelve la ruta creada o "" si no había nada.
func backup(destino, sufijo string, t time.Time) (string, error) {
	if _, err := os.Lstat(destino); os.IsNotExist(err) {
		return "", nil
	}
	bk := uniqueBackup(destino, sufijo, t)
	if err := os.Rename(destino, bk); err != nil {
		return "", fmt.Errorf("respaldar %s: %w", destino, err)
	}
	return bk, nil
}

// checkNoSymlink rechaza destinos cuyo padre (dentro del home) sea un
// enlace simbólico: copiaría fuera del destino sin aviso.
func checkNoSymlink(destino, home string) error {
	for dir := filepath.Dir(destino); ; dir = filepath.Dir(dir) {
		if info, err := os.Lstat(dir); err == nil && info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("destino con padre simbólico, instale manualmente: %s", dir)
		}
		if dir == home || filepath.Dir(dir) == dir {
			return nil
		}
	}
}

// Install instala el plan en opts. Devuelve los respaldos creados.
func Install(fsys fs.FS, plan []catalog.Component, opts Options) ([]string, error) {
	home, ocDir, err := opts.Resolve()
	if err != nil {
		return nil, err
	}
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}
	var backups []string
	for _, c := range plan {
		dest := TargetAbs(c, home, ocDir)
		if err := checkNoSymlink(dest, home); err != nil {
			return backups, err
		}
		if c.Kind == catalog.KindSettings {
			if _, err := os.Lstat(dest); err == nil {
				continue // settings.json existente: intacto, como install.ps1
			}
		} else if bk, err := backup(dest, "backup", now); err != nil {
			return backups, err
		} else if bk != "" {
			backups = append(backups, bk)
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return backups, err
		}
		switch c.Kind {
		case catalog.KindDir:
			err = copyDir(fsys, c.Source, dest)
		default:
			err = copyFile(fsys, c.Source, dest)
		}
		if err != nil {
			return backups, fmt.Errorf("%s (%s -> %s): %w", c.Name, c.Source, dest, err)
		}
	}
	return backups, nil
}

func filePerm(name string) os.FileMode {
	if strings.HasSuffix(name, ".sh") || strings.HasSuffix(name, ".py") {
		return 0o755
	}
	return 0o644
}

func copyFile(fsys fs.FS, source, dest string) error {
	in, err := fsys.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	return writeDest(dest, in)
}

func writeDest(dest string, in io.Reader) error {
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, filePerm(dest))
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// copyDir copia recursivamente source (en el embed) a dest.
func copyDir(fsys fs.FS, source, dest string) error {
	return fs.WalkDir(fsys, source, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		in, err := fsys.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return writeDest(target, in)
	})
}

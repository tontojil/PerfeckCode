// Paquete uninstall: retira lo instalado sin borrar settings.json.
//
// Por defecto mueve cada destino a <destino>.uninstall-<marca> (reversible);
// con Delete=true lo elimina. Los respaldos .backup-* previos no se tocan.
package uninstall

import (
	"fmt"
	"os"
	"time"

	"github.com/tontojil/perfeckcode/internal/catalog"
	"github.com/tontojil/perfeckcode/internal/installer"
)

// Options: Delete elimina en vez de mover a respaldo reversible.
// Now vive solo en installer.Options (embebido): declararlo aquí lo
// sombrearía y los valores inyectados vía installer.Options se ignorarían.
type Options struct {
	installer.Options
	Delete bool
}

// Run desinstala el plan completo (V1+V2 deduplicado). Devuelve las rutas retiradas.
func Run(opts Options) ([]string, error) {
	home, ocDir, err := opts.Resolve()
	if err != nil {
		return nil, err
	}
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}
	var removed []string
	for _, c := range catalog.UninstallPlan() {
		dest := installer.TargetAbs(c, home, ocDir)
		if _, err := os.Lstat(dest); os.IsNotExist(err) {
			continue
		}
		if opts.Delete {
			if err := os.RemoveAll(dest); err != nil {
				return removed, fmt.Errorf("%s: %w", c.Name, err)
			}
		} else {
			bk := fmt.Sprintf("%s.uninstall-%s", dest, now.Format("20060102-150405"))
			for i := 1; ; i++ {
				if _, err := os.Lstat(bk); os.IsNotExist(err) {
					break
				}
				bk = fmt.Sprintf("%s.uninstall-%s-%d", dest, now.Format("20060102-150405"), i)
			}
			if err := os.Rename(dest, bk); err != nil {
				return removed, fmt.Errorf("%s: %w", c.Name, err)
			}
		}
		removed = append(removed, dest)
	}
	return removed, nil
}

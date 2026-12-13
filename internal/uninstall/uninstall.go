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
	home, ocDir, codexDir, err := opts.Resolve()
	if err != nil {
		return nil, err
	}
	// Misma resolución que install con los mismos flags y entorno:
	// --antigravity-dir gana; un --home explícito aísla en ese home;
	// con home implícito se honra $ANTIGRAVITY_CONFIG_DIR; el legado
	// solo si ya existe; por defecto ~/.gemini/config.
	agDir := installer.ResolveAntigravityDir(home, opts.AntigravityDir, opts.Home != "")
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}
	var removed []string
	var dests []string
	for _, c := range catalog.UninstallPlan() {
		dest := installer.TargetAbsWith(c, home, ocDir, codexDir, agDir)
		dests = append(dests, dest)
		if _, err := os.Lstat(dest); os.IsNotExist(err) {
			continue
		}
		if opts.Delete {
			if err := os.RemoveAll(dest); err != nil {
				return removed, fmt.Errorf("%s: %w", c.Name, err)
			}
		} else {
			// Mismo criterio que installer.uniqueBackup: ante un error que
			// no sea ENOENT, abortar en vez de iterar nombres sin fin.
			bk := fmt.Sprintf("%s.uninstall-%s", dest, now.Format("20060102-150405"))
		loop:
			for i := 1; ; i++ {
				switch _, err := os.Lstat(bk); {
				case err == nil:
					bk = fmt.Sprintf("%s.uninstall-%s-%d", dest, now.Format("20060102-150405"), i)
				case os.IsNotExist(err):
					if err := os.Rename(dest, bk); err != nil {
						return removed, fmt.Errorf("%s: %w", c.Name, err)
					}
					// Manifiesto del respaldo reversible (T9): sin checksum,
					// la dedup solo aplica a respaldos de install. Un fallo
					// aquí es aviso: el árbol reversible ya está creado.
					if rerr := installer.RecordBackup(bk, installer.BackupSourceUninstall, now, ""); rerr != nil && opts.Warn != nil {
						opts.Warn(fmt.Sprintf("respaldo %s: no se pudo escribir el manifiesto: %v", bk, rerr))
					}
					break loop
				default:
					return removed, fmt.Errorf("%s: comprobar respaldo %s: %w", c.Name, bk, err)
				}
			}
		}
		removed = append(removed, dest)
	}
	// Poda (T9): tras un uninstall exitoso, cada destino conserva como
	// máximo la retención configurada de árboles .uninstall-*. Los
	// .backup-* de install quedan intactos: la poda es solo de su propia
	// familia. Los fallos de poda son avisos, jamás invalidan el
	// uninstall que exitó.
	for _, dest := range dests {
		if perr := opts.Options.PruneDest(dest, installer.BackupSourceUninstall); perr != nil && opts.Warn != nil {
			opts.Warn(fmt.Sprintf("poda de %s: %v", dest, perr))
		}
	}
	return removed, nil
}

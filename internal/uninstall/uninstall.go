// Paquete uninstall: retira lo instalado sin borrar settings.json.
//
// Por defecto mueve cada destino a <destino>.uninstall-<marca> (reversible);
// con Delete=true lo elimina. Los respaldos .backup-* previos no se tocan.
//
// T8/T10: con un estado válido (<home>/.perfeckcode/state.json) retira
// SOLO las rutas registradas cuyo contenido conserva la huella grabada
// en el install (prueba de propiedad, diseño MIT de gentle-ai y tgrep):
// lo modificado desde el install se informa y se deja en su lugar, y lo
// extranjero jamás se toca. Sin estado válido (o corrupto) degrada al
// comportamiento de catálogo — los destinos actuales del catálogo —
// avisando en voz alta: nada se adivina.
package uninstall

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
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

	// Retry (T12) aplica el MISMO reintento acotado del instalador a las
	// operaciones idempotentes del uninstall: el rename reversible y el
	// RemoveAll de --delete (repetir cualquiera deja el mismo resultado
	// final). nil usa installer.DefaultRetryPolicy (calendario
	// RetryDelays). Inyectable para que los tests no duerman; un
	// predicado o sueño nil dentro de la política se completa con los de
	// producción (installer.TransientFS, time.Sleep).
	Retry *installer.RetryPolicy

	// Rename y RemoveTree son las primitivas de sistema de archivos del
	// uninstall (nil usa os.Rename y os.RemoveAll). Inyectables en los
	// tests para simular un archivo sostenido por otro proceso sin
	// depender del GOOS del host. No reemplazan a installer.Options.
	// RemoveAll (que sigue vigente SOLO para la poda).
	Rename     func(from, to string) error
	RemoveTree func(path string) error
}

// warnSi emite un aviso si hay escritor de avisos (Warn puede ser nil
// en llamadores directos, igual que el resto del paquete).
func (o Options) warnSi(format string, args ...any) {
	if o.Warn != nil {
		o.Warn(fmt.Sprintf(format, args...))
	}
}

// politicaReintento devuelve la política de reintento acotado (T12)
// efectiva: la inyectada o la de producción (installer.DefaultRetryPolicy,
// calendario RetryDelays). Un predicado o sueño nil dentro de la política
// se completa con los de producción.
func (o Options) politicaReintento() installer.RetryPolicy {
	p := installer.DefaultRetryPolicy()
	if o.Retry != nil {
		p = *o.Retry
	}
	if p.Transient == nil {
		p.Transient = installer.TransientFS
	}
	if p.Sleep == nil {
		p.Sleep = time.Sleep
	}
	return p
}

// renombrar mueve from a to con la primitiva inyectada (os.Rename por
// defecto), igual que el resto de las inyecciones del paquete.
func (o Options) renombrar(from, to string) error {
	if o.Rename != nil {
		return o.Rename(from, to)
	}
	return os.Rename(from, to)
}

// borrarArbol elimina path con la primitiva inyectada (os.RemoveAll por
// defecto), igual que renombrar.
func (o Options) borrarArbol(path string) error {
	if o.RemoveTree != nil {
		return o.RemoveTree(path)
	}
	return os.RemoveAll(path)
}

// Run desinstala lo instalado. Con estado válido usa el ledger de
// propiedad (solo rutas registradas con huella coincidente); sin estado
// válido degrada al comportamiento de catálogo avisando. Devuelve las
// rutas retiradas.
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
	// Lock (T10): igual que install, un uninstall simultáneo sobre los
	// mismos destinos se rechaza con un mensaje claro.
	release, err := installer.AcquireLock(home, opts.LockStaleAfter)
	if err != nil {
		return nil, err
	}
	defer release()

	// Estado (T10): válido → modo propiedad; corrupto o ausente →
	// degradación al catálogo, en voz alta y sin adivinar borrados.
	state, found, err := installer.LoadState(home)
	if err != nil {
		opts.warnSi("el estado de instalación en %s es ilegible (%v): se usa el comportamiento de catálogo; los destinos del catálogo pueden incluir archivos creados o modificados por el usuario", installer.StatePath(home), err)
		found = false
	}
	var removed []string
	var dests []string
	if found {
		// Modo propiedad: allowlist exacta del ledger (diseño tgrep).
		rutas := make([]string, 0, len(state.Files))
		for ruta := range state.Files {
			rutas = append(rutas, ruta)
		}
		sort.Strings(rutas)
		for _, dest := range rutas {
			entry := state.Files[dest]
			dests = append(dests, dest)
			if entry.Kind == string(catalog.KindSettings) {
				// settings.json/config.toml/mcp_config.json: create-only
				// se lo debe a que el usuario los completa; jamás se tocan.
				continue
			}
			info, lerr := os.Lstat(dest)
			if os.IsNotExist(lerr) {
				continue // ya retirado: idempotente
			}
			if lerr != nil {
				opts.warnSi("%s: no se pudo comprobar (%v): se deja en su lugar", dest, lerr)
				continue
			}
			if info.Mode()&os.ModeSymlink != 0 {
				opts.warnSi("%s es un enlace simbólico: no se toca (propiedad no demostrable)", dest)
				continue
			}
			huella, herr := installer.PathHash(dest)
			if herr != nil {
				opts.warnSi("%s: no se pudo calcular la huella de contenido (%v): se deja en su lugar", dest, herr)
				continue
			}
			if huella != entry.Sha256 {
				opts.warnSi("%s cambió desde el install (huella distinta a la registrada): se deja en su lugar", dest)
				continue
			}
			if err := quitar(dest, now, opts); err != nil {
				return removed, err
			}
			removed = append(removed, dest)
		}
	} else {
		// Degradación (T10): comportamiento de catálogo, avisando en voz
		// alta. Con un estado ausente o corrupto, las rutas que el
		// catálogo nombra hoy pueden incluir archivos creados o
		// modificados por el usuario: se retiran igual que antes del
		// ledger, pero el aviso lo dice explícitamente.
		opts.warnSi("no hay estado de instalación válido en %s: se usa el comportamiento de catálogo; los destinos del catálogo pueden incluir archivos creados o modificados por el usuario", installer.StatePath(home))
		for _, c := range catalog.UninstallPlan() {
			dest := installer.TargetAbsWith(c, home, ocDir, codexDir, agDir)
			dests = append(dests, dest)
			if _, err := os.Lstat(dest); os.IsNotExist(err) {
				continue
			}
			if err := quitarPlan(dest, c.Name, now, opts); err != nil {
				return removed, err
			}
			removed = append(removed, dest)
		}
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

// quitar retira una ruta registrada: --delete la elimina; por defecto la
// mueve a <dest>.uninstall-<marca> con su manifiesto reversible (T9).
func quitar(dest string, now time.Time, opts Options) error {
	if opts.Delete {
		return opts.politicaReintento().Do(func() error { return opts.borrarArbol(dest) })
	}
	return moverReversible(dest, filepath.Base(dest), now, opts)
}

// quitarPlan retira un destino del catálogo (degradación): conserva los
// nombres de error de la versión previa al ledger, que nombran el
// componente.
func quitarPlan(dest, nombre string, now time.Time, opts Options) error {
	if opts.Delete {
		if err := opts.politicaReintento().Do(func() error { return opts.borrarArbol(dest) }); err != nil {
			return fmt.Errorf("%s: %w", nombre, err)
		}
		return nil
	}
	if err := moverReversible(dest, nombre, now, opts); err != nil {
		return fmt.Errorf("%s: %w", nombre, err)
	}
	return nil
}

// moverReversible mueve dest a <dest>.uninstall-<marca> (con desempate
// -N, mismo criterio que installer.uniqueBackup: ante un error que no
// sea ENOENT, abortar) y le escribe el manifiesto reversible (T9). El
// rename va envuelto en el reintento acotado del instalador (T12):
// repetirlo es idempotente — bk se comprobó inexistente y el rename es
// atómico; un fallo permanente vuelve sin cambios, igual que siempre.
func moverReversible(dest, nombre string, now time.Time, opts Options) error {
	bk := fmt.Sprintf("%s.uninstall-%s", dest, now.Format("20060102-150405"))
	for i := 1; ; i++ {
		switch _, err := os.Lstat(bk); {
		case err == nil:
			bk = fmt.Sprintf("%s.uninstall-%s-%d", dest, now.Format("20060102-150405"), i)
		case os.IsNotExist(err):
			if rerr := opts.politicaReintento().Do(func() error { return opts.renombrar(dest, bk) }); rerr != nil {
				return rerr
			}
			// Manifiesto del respaldo reversible (T9): sin checksum, la
			// dedup solo aplica a respaldos de install. Un fallo aquí es
			// aviso: el árbol reversible ya está creado.
			if rerr := installer.RecordBackup(bk, installer.BackupSourceUninstall, now, ""); rerr != nil && opts.Warn != nil {
				opts.Warn(fmt.Sprintf("respaldo %s: no se pudo escribir el manifiesto: %v", bk, rerr))
			}
			return nil
		default:
			return fmt.Errorf("%s: comprobar respaldo %s: %w", nombre, bk, err)
		}
	}
}

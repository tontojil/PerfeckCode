// Reintento acotado ante archivos sostenidos por otro proceso (T12).
//
// Defecto: en Windows, un install que reemplaza un árbol mientras un
// editor, un antivirus o el shell del usuario sostiene un archivo falla
// con ERROR_SHARING_VIOLATION, ERROR_LOCK_VIOLATION o
// ERROR_ACCESS_DENIED y aborta, sin ningún reintento. Patrón (MIT) de
// Gentleman-Programming/gentle-ai, internal/fsbusy: un predicado que
// juzga qué errores son transitorios y un reintento acotado con espera
// inyectable, sin dependencias nuevas.
//
// Reglas:
//   - Solo se reintenta lo idempotente: el rename (backup) y el remove
//     (RemoveAll de la rama dedup) lo son, y la escritura de copia es
//     temporal + rename (writeDest) repetida desde una fuente reabierta
//     o releyendo bytes ya en memoria: repetirla completa deja el mismo
//     destino final.
//   - Los fallos permanentes NO se reintentan: vuelven de inmediato,
//     igual que siempre. Uno que persiste (p. ej. un permiso) sale tras
//     el tope de intentos con el MISMO error, sin cambios.
//   - Los reintentos y las esperas son constantes documentadas
//     (RetryDelays, docs/quickstart.md).
package installer

import (
	"errors"
	"runtime"
	"strings"
	"syscall"
	"time"
)

// RetryDelays es la espera acotada entre reintentos (constante
// documentada en docs/quickstart.md): 5 reintentos con retroceso
// creciente, ~2.6 s en total; es el mismo calendario del instalador de
// gentle-ai. Tras el último intento el error original vuelve sin cambios.
var RetryDelays = []time.Duration{
	100 * time.Millisecond,
	250 * time.Millisecond,
	500 * time.Millisecond,
	750 * time.Millisecond,
	1000 * time.Millisecond,
}

// Códigos Win32 de "archivo en uso". El paquete syscall los declara por
// nombre solo con GOOS=windows; para mantener el ayudante en un solo
// archivo, sin dependencias nuevas y compilable en las tres plataformas
// (y ante cualquier build tag), se espejan por número con el nombre
// oficial de cada uno documentado aquí.
const (
	winAccessDenied     syscall.Errno = 5  // ERROR_ACCESS_DENIED
	winSharingViolation syscall.Errno = 32 // ERROR_SHARING_VIOLATION
	winLockViolation    syscall.Errno = 33 // ERROR_LOCK_VIOLATION
)

// transientWindows juzga los códigos de Windows: los tres que un handle
// que se cierra puede despejar son transitorios; el resto no.
func transientWindows(errno syscall.Errno) bool {
	switch errno {
	case winSharingViolation, winLockViolation, winAccessDenied:
		return true
	}
	return false
}

// transientPOSIX juzga los equivalentes POSIX: EACCES (access denied),
// EBUSY (recurso en uso, el análogo de sharing violation) y EAGAIN
// (la operación se bloquearía, el análogo de lock violation).
func transientPOSIX(errno syscall.Errno) bool {
	switch errno {
	case syscall.EACCES, syscall.EBUSY, syscall.EAGAIN:
		return true
	}
	return false
}

// TransientFS reporta si err es un fallo que un handle que se cierra
// puede despejar: en Windows los tres códigos de "archivo en uso"; en
// las demás plataformas, sus equivalentes POSIX. Un error genérico o
// permanente (ENOENT, EEXIST, ...) no es transitorio.
func TransientFS(err error) bool {
	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return false
	}
	if runtime.GOOS == "windows" {
		return transientWindows(errno)
	}
	return transientPOSIX(errno)
}

// RetryPolicy decide qué errores son transitorios y cuánto esperar entre
// intentos. Sleep es inyectable para que los tests no duerman.
type RetryPolicy struct {
	Delays    []time.Duration
	Sleep     func(time.Duration)
	Transient func(error) bool
}

// DefaultRetryPolicy es la política de producción: las esperas
// documentadas, el sueño real y el predicado TransientFS.
func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{Delays: RetryDelays, Sleep: time.Sleep, Transient: TransientFS}
}

// Do ejecuta la operación y la repite mientras falle con un error
// transitorio, a lo sumo len(Delays) veces más (el tope documentado).
// Un error no transitorio vuelve de inmediato y el que persiste tras el
// último intento vuelve SIN CAMBIOS — mismo tipo y mensaje — así que un
// fallo permanente sale igual que siempre, solo más tarde.
func (p RetryPolicy) Do(operacion func() error) error {
	err := operacion()
	for _, espera := range p.Delays {
		if err == nil || !p.Transient(err) {
			return err
		}
		p.Sleep(espera)
		err = operacion()
	}
	return err
}

// retryFS aplica el reintento acotado de producción a una operación de
// archivo del instalador. El llamador garantiza que la operación es
// idempotente (ver retry.go arriba): repetirla deja el mismo resultado.
func retryFS(operacion func() error) error {
	return DefaultRetryPolicy().Do(operacion)
}

// ===== Comillas de shell para las rutas que el binario sugiere (T12) =====
//
// Los mensajes que sugieren una acción a mano (eliminar el lock
// huérfano, instalar un destino simbólico a mano) incrustan rutas
// resueltas: en Windows, una ruta con backslashes o espacios sin
// comillas no se puede pegar en el shell. QuotePath devuelve la forma
// pegable según la plataforma del binario; los ayudantes por plataforma
// son funciones puras para poder probarlos en cualquier GOOS.

// QuotePath devuelve la ruta en la forma que el usuario puede pegar
// directo en su shell para referirse a ella: comillas dobles en Windows
// (cmd.exe y PowerShell) y comillas simples en POSIX (todo literal).
func QuotePath(p string) string {
	if runtime.GOOS == "windows" {
		return quoteWindows(p)
	}
	return quotePOSIX(p)
}

// quotePOSIX encierra p entre comillas simples: dentro de ellas bash y
// zsh toman TODO literal (backslashes incluidos). Una comilla simple
// embebida se cierra, se escapa y se reabre ('mi'\”skills').
func quotePOSIX(p string) string {
	return "'" + strings.ReplaceAll(p, "'", `'\''`) + "'"
}

// quoteWindows encierra p entre comillas dobles, la forma que cmd.exe y
// PowerShell aceptan para rutas con espacios y backslashes. Una comilla
// doble embebida se dobla (""), válido en ambos shells.
func quoteWindows(p string) string {
	return `"` + strings.ReplaceAll(p, `"`, `""`) + `"`
}

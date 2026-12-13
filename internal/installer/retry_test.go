// Tests del reintento acotado (T12) y del ayudante de comillas.
//
// Vive en `package installer` (no en installer_test) para poder probar
// los predicados por plataforma (transientWindows/transientPOSIX) como
// funciones puras: así los tres códigos de Windows y sus equivalentes
// POSIX quedan cubiertos en CUALQUIER plataforma donde corran los tests,
// sin depender del GOOS del host.
package installer

import (
	"errors"
	"io/fs"
	"runtime"
	"syscall"
	"testing"
	"time"
)

// errorTransitorio devuelve un error que TransientFS juzga transitorio
// en la plataforma que corre el test: en Windows un código de "archivo
// en uso"; en las demás, su equivalente POSIX.
func errorTransitorio() error {
	if runtime.GOOS == "windows" {
		return &fs.PathError{Op: "rename", Path: "x", Err: winLockViolation}
	}
	return &fs.PathError{Op: "rename", Path: "x", Err: syscall.EAGAIN}
}

// envuelto compone un errno en un error de sistema de archivos real,
// como lo devuelven os.Rename/os.Remove/os.OpenFile.
func envuelto(errno syscall.Errno) error {
	return &fs.PathError{Op: "rename", Path: "x", Err: errno}
}

func TestTransientWindowsReconoceLosTresCodigos(t *testing.T) {
	for _, tc := range []struct {
		errno  syscall.Errno
		nombre string
	}{
		{winSharingViolation, "ERROR_SHARING_VIOLATION"},
		{winLockViolation, "ERROR_LOCK_VIOLATION"},
		{winAccessDenied, "ERROR_ACCESS_DENIED"},
	} {
		if !transientWindows(tc.errno) {
			t.Fatalf("%s (%d) debía ser transitorio", tc.nombre, tc.errno)
		}
	}
	// Rechaza el resto de los códigos de Windows.
	for _, errno := range []syscall.Errno{2 /* ERROR_FILE_NOT_FOUND */, 0, 80 /* ERROR_FILE_EXISTS */} {
		if transientWindows(errno) {
			t.Fatalf("errno %d no debía ser transitorio en Windows", errno)
		}
	}
}

func TestTransientPOSIXReconoceLosEquivalentes(t *testing.T) {
	for _, tc := range []struct {
		errno  syscall.Errno
		nombre string
	}{
		{syscall.EACCES, "EACCES"},
		{syscall.EBUSY, "EBUSY"},
		{syscall.EAGAIN, "EAGAIN"},
	} {
		if !transientPOSIX(tc.errno) {
			t.Fatalf("%s debía ser transitorio en POSIX", tc.nombre)
		}
	}
	// Rechaza los permanentes.
	for _, tc := range []struct {
		errno  syscall.Errno
		nombre string
	}{
		{syscall.ENOENT, "ENOENT"},
		{syscall.EEXIST, "EEXIST"},
		{syscall.EINVAL, "EINVAL"},
	} {
		if transientPOSIX(tc.errno) {
			t.Fatalf("%s no debía ser transitorio en POSIX", tc.nombre)
		}
	}
}

func TestTransientFSDespachaPorPlataforma(t *testing.T) {
	if runtime.GOOS == "windows" {
		if !TransientFS(envuelto(winLockViolation)) {
			t.Fatal("en Windows el código de lock debía ser transitorio")
		}
		if TransientFS(envuelto(syscall.ENOENT)) {
			t.Fatal("en Windows ENOENT no debía ser transitorio")
		}
	} else {
		if !TransientFS(envuelto(syscall.EACCES)) {
			t.Fatal("fuera de Windows EACCES debía ser transitorio")
		}
		if TransientFS(envuelto(winSharingViolation)) {
			t.Fatal("fuera de Windows un errno 32 debía juzgarse por su valor POSIX, no por el de Windows")
		}
	}
	// Un error genérico sin errno jamás es transitorio.
	if TransientFS(errors.New("boom")) {
		t.Fatal("un error genérico no debía ser transitorio")
	}
	if TransientFS(nil) {
		t.Fatal("nil no debía ser transitorio")
	}
}

// politicaPrueba arma la política con la espera grabada (rápida) y el
// predicado real de producción.
func politicaPrueba(esperas *[]time.Duration) RetryPolicy {
	return RetryPolicy{
		Delays:    RetryDelays,
		Sleep:     func(d time.Duration) { *esperas = append(*esperas, d) },
		Transient: TransientFS,
	}
}

func TestRetryDoExitoEnElTercerIntento(t *testing.T) {
	var esperas []time.Duration
	llamadas := 0
	err := politicaPrueba(&esperas).Do(func() error {
		llamadas++
		if llamadas <= 3 {
			return errorTransitorio()
		}
		return nil
	})
	if err != nil {
		t.Fatalf("el reintento debía terminar en éxito al 4º intento: %v", err)
	}
	if llamadas != 4 {
		t.Fatalf("llamadas = %d, se esperaban 4 (3 fallos + 1 éxito)", llamadas)
	}
	if len(esperas) != 3 {
		t.Fatalf("esperas = %v, se esperaban 3", esperas)
	}
	for i, d := range esperas {
		if d != RetryDelays[i] {
			t.Fatalf("espera[%d] = %v, se esperaba %v (retroceso documentado)", i, d, RetryDelays[i])
		}
	}
}

func TestRetryDoSeRindeTrasElTopeYDevuelveElErrorOriginal(t *testing.T) {
	var esperas []time.Duration
	origen := errorTransitorio()
	llamadas := 0
	err := politicaPrueba(&esperas).Do(func() error {
		llamadas++
		return origen
	})
	if err != origen {
		t.Fatalf("tras el tope debía volver el MISMO error original, volvió %v", err)
	}
	if llamadas != len(RetryDelays)+1 {
		t.Fatalf("llamadas = %d, se esperaban %d (el tope documentado: primer intento + %d reintentos)", llamadas, len(RetryDelays)+1, len(RetryDelays))
	}
	if len(esperas) != len(RetryDelays) {
		t.Fatalf("esperas = %d, se esperaban %d", len(esperas), len(RetryDelays))
	}
}

func TestRetryDoNoReintentaErrorPermanente(t *testing.T) {
	// Política de producción (time.Sleep real): el error permanente sale
	// de inmediato, sin una sola espera, igual que siempre.
	origen := envuelto(syscall.ENOENT)
	llamadas := 0
	err := DefaultRetryPolicy().Do(func() error {
		llamadas++
		return origen
	})
	if err != origen {
		t.Fatalf("el error permanente debía volver sin cambios, volvió %v", err)
	}
	if llamadas != 1 {
		t.Fatalf("un error permanente no se reintenta: llamadas = %d, se esperaba 1", llamadas)
	}
}

func TestQuotePOSIXPegable(t *testing.T) {
	cases := []struct{ in, want string }{
		// Ruta de Windows: entre comillas simples el backslash es
		// literal en bash/zsh, pegable tal cual.
		{`C:\Program Files\Perfeck Code\settings.json`, `'C:\Program Files\Perfeck Code\settings.json'`},
		{`/home/usuario/Mis Archivos/skills`, `'/home/usuario/Mis Archivos/skills'`},
		// Comilla simple embebida: cierre, comilla escapada y reapertura.
		{`mi'skills`, `'mi'\''skills'`},
	}
	for _, tc := range cases {
		if got := quotePOSIX(tc.in); got != tc.want {
			t.Fatalf("quotePOSIX(%q) = %s, se esperaba %s", tc.in, got, tc.want)
		}
	}
}

func TestQuoteWindowsPegable(t *testing.T) {
	cases := []struct{ in, want string }{
		// Comillas dobles: cmd.exe y PowerShell pegan la ruta con
		// espacios y backslashes tal cual.
		{`C:\Program Files\Perfeck Code\settings.json`, `"C:\Program Files\Perfeck Code\settings.json"`},
		{`/home/usuario/Mis Archivos/skills`, `"/home/usuario/Mis Archivos/skills"`},
		// Comilla doble embebida: doblada, forma válida en cmd y PowerShell.
		{`dir con "comillas"`, `"dir con ""comillas"""`},
	}
	for _, tc := range cases {
		if got := quoteWindows(tc.in); got != tc.want {
			t.Fatalf("quoteWindows(%q) = %s, se esperaba %s", tc.in, got, tc.want)
		}
	}
}

func TestQuotePathDespachaPorPlataforma(t *testing.T) {
	ruta := `C:\Users\foo bar\install.lock`
	want := quotePOSIX(ruta)
	if runtime.GOOS == "windows" {
		want = quoteWindows(ruta)
	}
	if got := QuotePath(ruta); got != want {
		t.Fatalf("QuotePath = %s, se esperaba %s para %s", got, want, runtime.GOOS)
	}
}

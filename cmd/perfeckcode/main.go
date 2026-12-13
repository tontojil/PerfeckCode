// Punto de entrada del CLI perfeckcode. Deliberadamente mínimo:
// toda la lógica vive en internal/ (mismo patrón que gentle-ai).
package main

import (
	"fmt"
	"os"

	"github.com/tontojil/perfeckcode/internal/app"
)

// version la fija GoReleaser vía -ldflags -X main.version=...
var version = "dev"

func main() {
	app.Version = version
	if code := app.Run(os.Args[1:], os.Stdout, os.Stderr); code != 0 {
		fmt.Fprintln(os.Stderr, "perfeckcode terminó con error (código", code, ")")
		os.Exit(code)
	}
}

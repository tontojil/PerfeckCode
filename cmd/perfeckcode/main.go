// Punto de entrada del CLI perfeckcode. Deliberadamente mínimo:
// toda la lógica vive en internal/ (mismo patrón que gentle-ai).
package main

import (
	"os"

	"github.com/tontojil/perfeckcode/internal/app"
)

// version la fija GoReleaser vía -ldflags -X main.version=...
var version = "dev"

func main() {
	app.Version = version
	// app.Run ya reporta el detalle en stderr; aquí solo se propaga el código.
	if code := app.Run(os.Args[1:], os.Stdout, os.Stderr); code != 0 {
		os.Exit(code)
	}
}

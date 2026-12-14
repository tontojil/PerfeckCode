import { expect } from "bun:test"
import { existsSync, readFileSync, statSync } from "node:fs"

// Windows no modela los bits de permisos POSIX: stat().mode reporta 0o666 para
// archivos regulares sin importar el modo que el instalador escribio, por lo que
// la asercion estricta (0o600/0o640) solo es evaluable en plataformas POSIX.
// En Windows se afirma lo que ahi si es comprobable: el archivo existe y su
// contenido es legible; los llamadores ya afirman los bytes exactos.
export function expectFileMode(path: string, expected: number): void {
  if (process.platform === "win32") {
    expect(existsSync(path)).toBe(true)
    expect(() => readFileSync(path)).not.toThrow()
    return
  }
  expect(statSync(path).mode & 0o777).toBe(expected)
}

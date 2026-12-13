#Requires -Version 5.1
# Instalador PerfeckCode (Windows). Compila el binario Go y delega en el:
# el binario respalda cada destino como .backup-<fecha> antes de copiar
# (mismo contrato que el instalador PowerShell original) y nunca pisa
# settings.json.
# Uso V1 = opencode actual: powershell -ExecutionPolicy Bypass -File install.ps1
# Uso V2 (OpenCode 2.0):    powershell -ExecutionPolicy Bypass -File install.ps1 -Version V2
# Requiere Go en PATH, o use el binario de un release: perfeckcode install --version v1|v2
param([string]$Version = "V1", [string]$HomeDir = "")
$ErrorActionPreference = "Stop"
if ($Version -notin @("V1", "V2", "v1", "v2", "1", "2")) { throw "Version no soportada: $Version (use V1 o V2)" }
if ($HomeDir -and $HomeDir.StartsWith("-")) { throw "--home requiere una ruta, no '$HomeDir'" }
if ($PSScriptRoot) { $Repo = $PSScriptRoot } else { $Repo = Split-Path -Parent $MyInvocation.MyCommand.Path }

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    throw "Go no esta en PATH. Instalelo (https://go.dev/dl) o descargue perfeckcode.exe desde Releases y ejecute: perfeckcode install"
}

# Binario temporal bajo el repo (no en %TEMP%): AppLocker/antivirus suelen
# bloquear ejecuciones desde directorios de usuario. La carpeta se borra al salir.
$BinDir = Join-Path $Repo (".perfeckcode-bin-" + [guid]::NewGuid().ToString("N"))
try {
    # CreateDirectory (.NET): sin interpretación de comodines de -Path.
    [System.IO.Directory]::CreateDirectory($BinDir) | Out-Null
} catch {
    # Repo de solo lectura: fallback a %TEMP% (si existe) con aviso claro.
    if (-not $env:TEMP) { throw "No se pudo crear el temporal bajo el repo ni hay TEMP disponible: $($_.Exception.Message)" }
    $BinDir = Join-Path $env:TEMP ("perfeckcode-bin-" + [guid]::NewGuid().ToString("N"))
    try { [System.IO.Directory]::CreateDirectory($BinDir) | Out-Null }
    catch { throw "No se pudo crear un directorio temporal ni bajo el repo ni en TEMP: $($_.Exception.Message)" }
}
$Bin = Join-Path $BinDir "perfeckcode.exe"
try {
    Push-Location -LiteralPath $Repo
    try { & go build -o $Bin ./cmd/perfeckcode } finally { Pop-Location }
    if ($LASTEXITCODE -ne 0) { throw "go build fallo (codigo $LASTEXITCODE)" }
    $Ver = $Version.ToLowerInvariant()
    if ($Ver -eq "1") { $Ver = "v1" }
    if ($Ver -eq "2") { $Ver = "v2" }
    if ($HomeDir) { & $Bin install --version $Ver --home $HomeDir } else { & $Bin install --version $Ver }
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} finally {
    if (Test-Path -LiteralPath $BinDir) {
        try { Remove-Item -LiteralPath $BinDir -Recurse -Force -ErrorAction Stop }
        catch {
            # Reintento único tras pausa breve (antivirus/indexador reteniendo el .exe).
            Start-Sleep -Seconds 1
            try { Remove-Item -LiteralPath $BinDir -Recurse -Force -ErrorAction Stop }
            catch { Write-Warning "No se pudo eliminar el temporal $BinDir : $($_.Exception.Message). Está cubierto por .gitignore; bórrelo manualmente." }
        }
    }
}

#Requires -Version 5.1
# Instalador PerfeckCode (Windows). Compila el binario Go y delega en el.
# Uso V1 = opencode actual: powershell -ExecutionPolicy Bypass -File install.ps1
# Uso V2 (OpenCode 2.0):    powershell -ExecutionPolicy Bypass -File install.ps1 -Version V2
# Requiere Go en PATH, o use el binario de un release: perfeckcode install --version v1|v2
param([string]$Version = "V1", [string]$HomeDir = "")
$ErrorActionPreference = "Stop"
if ($PSScriptRoot) { $Repo = $PSScriptRoot } else { $Repo = Split-Path -Parent $MyInvocation.MyCommand.Path }

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    throw "Go no esta en PATH. Instalelo (https://go.dev/dl) o descargue perfeckcode.exe desde Releases y ejecute: perfeckcode install"
}

$Bin = Join-Path $env:TEMP ("perfeckcode-" + [guid]::NewGuid().ToString("N") + ".exe")
try {
    Push-Location -LiteralPath $Repo
    try { & go build -o $Bin ./cmd/perfeckcode } finally { Pop-Location }
    if ($LASTEXITCODE -ne 0) { throw "go build fallo (codigo $LASTEXITCODE)" }
    $Ver = $Version.ToLowerInvariant()
    if ($HomeDir) { & $Bin install --version $Ver --home $HomeDir } else { & $Bin install --version $Ver }
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} finally {
    if (Test-Path -LiteralPath $Bin) {
        try { Remove-Item -LiteralPath $Bin -Force -ErrorAction Stop }
        catch { Write-Warning "No se pudo eliminar el ejecutable temporal $Bin : $($_.Exception.Message)" }
    }
}

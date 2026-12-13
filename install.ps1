#Requires -Version 5.1
# Instalador PerfeckCode (Windows).
#
# Modo por defecto (no requiere Go ni elevacion): descarga el binario de un
# release publicado, verifica su SHA-256 contra checksums.txt del release y
# lo copia a %LOCALAPPDATA%\PerfeckCode\bin (o -BinDir). Un checksum que no
# coincida aborta mostrando el hash esperado y el obtenido.
#
#   powershell -ExecutionPolicy Bypass -File install.ps1 [-Version vX.Y.Z] [-AddToPath]
#
# Nunca pide elevacion ni escribe en rutas de administrador: el destino por
# defecto es un directorio del usuario y solo se actualiza el PATH de
# usuario, y solo si se pasa -AddToPath.
#
# Modo -FromSource: compila el binario con Go desde el checkout que contiene
# este script y delega en `perfeckcode install`. Requiere Go en PATH. El
# binario respalda cada destino como .backup-<fecha> antes de copiar y
# nunca pisa settings.json (contrato del instalador Go).
#
# Nota de compatibilidad: -Version ya no selecciona el perfil de instalacion
# (V1/V2) sino la version del release (vX.Y.Z); el perfil se elige con -V2.
param(
    [string]$Version = "",
    [string]$BinDir = "",
    [string]$HomeDir = "",
    [switch]$V2,
    [switch]$FromSource,
    [switch]$DryRun,
    [switch]$AddToPath,
    [switch]$Help
)
$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"
try { [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12 } catch { }

$RepoSlug = "tontojil/PerfeckCode"
$BinaryName = "perfeckcode.exe"
$ReleaseBase = "https://github.com/$RepoSlug/releases"
$ProfileName = "v1"
if ($V2) { $ProfileName = "v2" }

function Write-Usage {
    @'
Instalador PerfeckCode (Windows)

Uso: powershell -ExecutionPolicy Bypass -File install.ps1 [opciones]

  -Version vX.Y.Z  Instala ese release concreto (por defecto: el ultimo publicado)
  -BinDir DIR      Directorio de instalacion del binario
                   (por defecto: %LOCALAPPDATA%\PerfeckCode\bin)
  -V2              Perfil OpenCode 2.0 (por defecto: v1) para `perfeckcode install`
  -HomeDir DIR     Directorio base para `perfeckcode install` (reenviado)
  -FromSource      Compila el binario con Go desde este checkout (requiere Go)
  -DryRun          Muestra que descargaria y donde instalaria, sin hacer nada
  -AddToPath       Agrega el destino al PATH de usuario (nunca al de sistema)
  -Help            Muestra esta ayuda
'@ | Write-Output
}

function ConvertTo-LegacyProfile {
    # Compatibilidad con la semantica anterior: -Version V1|V2|1|2 era el
    # perfil de instalacion. Ahora eso lo hace -V2; se avisa y se mapea.
    param([string]$Value)
    if ($Value -match '^(V1|v1|1|V2|v2|2)$') {
        Write-Warning "install.ps1: -Version '$Value' ya no elige el release; ahora es el perfil de instalacion con -V2."
        if ($Value -match '2$') { $script:ProfileName = "v2" }
        return ""
    }
    return $Value
}

function Resolve-LatestVersion {
    $resp = Invoke-WebRequest -UseBasicParsing -Uri "$ReleaseBase/latest"
    $final = $null
    try { $final = $resp.BaseResponse.ResponseUri.AbsoluteUri } catch { }
    if (-not $final -and $resp.Content) {
        if ($resp.Content -match '/releases/tag/(v[0-9][^/"''<\s]+)') { return $Matches[1] }
    }
    if ($final -match '/tag/([^/]+)$') { return $Matches[1] }
    throw "install.ps1: no se pudo resolver el ultimo release publicado. Pase -Version vX.Y.Z."
}

function Get-Arch {
    # PROCESSOR_ARCHITEW6432 cubre PowerShell de 32 bits sobre Windows de 64.
    $raw = $env:PROCESSOR_ARCHITEW6432
    if (-not $raw) { $raw = $env:PROCESSOR_ARCHITECTURE }
    switch -Regex ($raw) {
        '^(AMD64|x86_64)$' { return "amd64" }
        '^ARM64$' { return "arm64" }
        default {
            throw "install.ps1: arquitectura no soportada: '$raw'. Soportadas: AMD64 y ARM64."
        }
    }
}

function Get-ExpectedChecksum {
    param([string]$SumsPath, [string]$Asset)
    $expected = $null
    $count = 0
    foreach ($line in (Get-Content -LiteralPath $SumsPath)) {
        if (-not $line) { continue }
        $parts = $line -split '\s+'
        if ($parts.Count -ge 2 -and $parts[$parts.Count - 1] -eq $Asset) {
            $expected = $parts[0].ToLowerInvariant()
            $count++
        }
    }
    if ($count -ne 1) {
        throw "install.ps1: checksums.txt no contiene exactamente una entrada para $Asset (encontradas: $count)."
    }
    return $expected
}

if ($Help) { Write-Usage; exit 0 }

if ($HomeDir -and $HomeDir.StartsWith("-")) {
    throw "install.ps1: -HomeDir requiere una ruta, no '$HomeDir'"
}

if ($Version) {
    $Version = ConvertTo-LegacyProfile -Value $Version
}
if ($Version -and $Version -notmatch '^v[0-9]+(\.[0-9]+){1,3}([-+][0-9A-Za-z.-]+)?$') {
    throw "install.ps1: -Version espera vX.Y.Z (ej. v1.2.3), recibido: '$Version'"
}

$Arch = Get-Arch

if (-not $BinDir) {
    if (-not $env:LOCALAPPDATA) {
        throw "install.ps1: LOCALAPPDATA no esta definida; pase -BinDir con un directorio del usuario."
    }
    $BinDir = Join-Path $env:LOCALAPPDATA "PerfeckCode\bin"
}

if (-not $Version) {
    $Version = Resolve-LatestVersion
}

$Asset = "perfeckcode_windows_$Arch.zip"
$AssetUrl = "$ReleaseBase/download/$Version/$Asset"
$SumsUrl = "$ReleaseBase/download/$Version/checksums.txt"
$RunCmd = "$BinaryName install --version $ProfileName"
$InstallArgs = @("install", "--version", $ProfileName)
if ($HomeDir) {
    $RunCmd = "$RunCmd --home $HomeDir"
    $InstallArgs += @("--home", $HomeDir)
}

if ($DryRun) {
    Write-Output "dry-run: SO=windows ARCH=$Arch"
    Write-Output "dry-run: release=$Version"
    Write-Output "dry-run: asset=$Asset"
    Write-Output "dry-run: url=$AssetUrl"
    Write-Output "dry-run: checksums=$SumsUrl (se verifica el SHA-256 del asset antes de extraer)"
    Write-Output "dry-run: destino=$BinDir"
    Write-Output "dry-run: AddToPath=$AddToPath"
    Write-Output "dry-run: despues de copiar se ejecutaria: $RunCmd"
    exit 0
}

if (-not $FromSource) {
    # Directorio temporal del release: se borra al salir (finally).
    $TmpRoot = Join-Path ([System.IO.Path]::GetTempPath()) ("perfeckcode-install-" + [guid]::NewGuid().ToString("N"))
    [System.IO.Directory]::CreateDirectory($TmpRoot) | Out-Null
    try {
        Write-Output "Descargando checksums: $SumsUrl"
        Invoke-WebRequest -UseBasicParsing -Uri $SumsUrl -OutFile (Join-Path $TmpRoot "checksums.txt")
        Write-Output "Descargando asset: $AssetUrl"
        $ZipPath = Join-Path $TmpRoot $Asset
        Invoke-WebRequest -UseBasicParsing -Uri $AssetUrl -OutFile $ZipPath

        $expected = Get-ExpectedChecksum -SumsPath (Join-Path $TmpRoot "checksums.txt") -Asset $Asset
        $actual = (Get-FileHash -LiteralPath $ZipPath -Algorithm SHA256).Hash.ToLowerInvariant()
        if ($actual -ne $expected) {
            throw "install.ps1: el checksum SHA-256 no coincide para $Asset.`n  esperado: $expected`n  obtenido: $actual`nAbortando: el archivo descargado no es el publicado en el release."
        }
        Write-Output "Checksum SHA-256 verificado contra checksums.txt."

        # Extrae solo el binario: el zip tambien trae README.md y LICENSE.
        try {
            [System.IO.Directory]::CreateDirectory($BinDir) | Out-Null
        } catch {
            throw "install.ps1: no se pudo crear $BinDir (¿requiere permisos de administrador? Use un directorio del usuario, ej. %LOCALAPPDATA%\PerfeckCode\bin): $($_.Exception.Message)"
        }
        $DestExe = Join-Path $BinDir $BinaryName
        Add-Type -AssemblyName System.IO.Compression.FileSystem
        $zip = [System.IO.Compression.ZipFile]::OpenRead($ZipPath)
        try {
            $entry = $zip.Entries | Where-Object { $_.FullName -eq $BinaryName } | Select-Object -First 1
            if (-not $entry) {
                throw "install.ps1: $Asset no contiene $BinaryName."
            }
            [System.IO.Compression.ZipFileExtensions]::ExtractToFile($entry, $DestExe, $true)
        } finally {
            $zip.Dispose()
        }
        Write-Output "Instalado: $DestExe"

        $onPath = ($env:Path -split ';') -contains $BinDir
        if (-not $onPath) {
            Write-Output "AVISO: $BinDir no esta en su PATH. Agreguelo al PATH de usuario, o vuelva a ejecutar con -AddToPath."
        }
        if ($AddToPath) {
            $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
            if (-not $userPath) { $userPath = "" }
            if (($userPath -split ';') -notcontains $BinDir) {
                [Environment]::SetEnvironmentVariable('Path', ($BinDir + ';' + $userPath).TrimEnd(';'), 'User')
                $env:Path = "$BinDir;$env:Path"
                Write-Output "PATH de usuario actualizado (abra un terminal nuevo para verlo)."
            }
        }

        & $DestExe @InstallArgs
        if ($LASTEXITCODE -ne 0) {
            throw "install.ps1: 'perfeckcode install' fallo (codigo $LASTEXITCODE)."
        }
    } finally {
        if (Test-Path -LiteralPath $TmpRoot) {
            try { Remove-Item -LiteralPath $TmpRoot -Recurse -Force -ErrorAction Stop }
            catch {
                # Reintento unico tras pausa breve (antivirus/indexador reteniendo el zip).
                Start-Sleep -Seconds 1
                try { Remove-Item -LiteralPath $TmpRoot -Recurse -Force -ErrorAction Stop }
                catch { Write-Warning "No se pudo eliminar el temporal $TmpRoot : $($_.Exception.Message). Borrelo manualmente." }
            }
        }
    }
} else {
    if ($PSScriptRoot) { $Repo = $PSScriptRoot } else { $Repo = Split-Path -Parent $MyInvocation.MyCommand.Path }
    if (-not (Test-Path -LiteralPath (Join-Path $Repo "go.mod"))) {
        throw "install.ps1: -FromSource requiere un checkout del repositorio (go.mod junto a install.ps1)."
    }
    if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
        throw "install.ps1: Go no esta en PATH. Instalelo (https://go.dev/dl) o use el instalador de release (comportamiento por defecto)."
    }
    if ($DryRun) {
        Write-Output "dry-run: modo -FromSource"
        Write-Output "dry-run: repo=$Repo"
        Write-Output "dry-run: compilaria con: go build -o <temporal>\$BinaryName ./cmd/perfeckcode"
        Write-Output "dry-run: despues de compilar se ejecutaria: $RunCmd"
        exit 0
    }
    # Binario temporal bajo el repo (no en %TEMP%): AppLocker/antivirus suelen
    # bloquear ejecuciones desde directorios de usuario. La carpeta se borra al salir.
    $BinDirTmp = Join-Path $Repo (".perfeckcode-bin-" + [guid]::NewGuid().ToString("N"))
    try {
        # CreateDirectory (.NET): sin interpretacion de comodines de -Path.
        [System.IO.Directory]::CreateDirectory($BinDirTmp) | Out-Null
    } catch {
        # Repo de solo lectura: fallback a %TEMP% (si existe) con aviso claro.
        if (-not $env:TEMP) { throw "install.ps1: no se pudo crear el temporal bajo el repo ni hay TEMP disponible: $($_.Exception.Message)" }
        $BinDirTmp = Join-Path $env:TEMP ("perfeckcode-bin-" + [guid]::NewGuid().ToString("N"))
        try { [System.IO.Directory]::CreateDirectory($BinDirTmp) | Out-Null }
        catch { throw "install.ps1: no se pudo crear un directorio temporal ni bajo el repo ni en TEMP: $($_.Exception.Message)" }
    }
    $Bin = Join-Path $BinDirTmp $BinaryName
    try {
        Push-Location -LiteralPath $Repo
        try { & go build -o $Bin ./cmd/perfeckcode } finally { Pop-Location }
        if ($LASTEXITCODE -ne 0) { throw "install.ps1: go build fallo (codigo $LASTEXITCODE)" }
        if ($HomeDir) { & $Bin install --version $ProfileName --home $HomeDir } else { & $Bin install --version $ProfileName }
        if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    } finally {
        if (Test-Path -LiteralPath $BinDirTmp) {
            try { Remove-Item -LiteralPath $BinDirTmp -Recurse -Force -ErrorAction Stop }
            catch {
                # Reintento unico tras pausa breve (antivirus/indexador reteniendo el .exe).
                Start-Sleep -Seconds 1
                try { Remove-Item -LiteralPath $BinDirTmp -Recurse -Force -ErrorAction Stop }
                catch { Write-Warning "No se pudo eliminar el temporal $BinDirTmp : $($_.Exception.Message). Esta cubierto por .gitignore; borrelo manualmente." }
            }
        }
    }
}

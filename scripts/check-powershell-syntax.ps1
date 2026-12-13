# Verifica que los scripts de PowerShell del repositorio no tengan errores de
# sintaxis, sin ejecutarlos. Lo invoca .github/workflows/ci-verify.yml.
#
# Compatible con PowerShell 5.1 y 7: sin operadores ternarios, sin `??` y sin
# encadenado con `&&`, que en 5.1 no existen.
$ErrorActionPreference = 'Stop'

$files = @(git ls-files '*.ps1')
$failed = 0

# Un glob vacío pasaría el gate sin revisar nada: se exige al menos un archivo.
if ($files.Count -eq 0) {
    Write-Host '::error::No se encontró ningún archivo de PowerShell que revisar'
    exit 1
}

foreach ($file in $files) {
    $tokens = $null
    $parseErrors = $null

    $null = [System.Management.Automation.Language.Parser]::ParseFile(
        (Resolve-Path -LiteralPath $file).Path,
        [ref]$tokens,
        [ref]$parseErrors)

    if ($parseErrors -and $parseErrors.Count -gt 0) {
        $failed = $failed + 1
        Write-Host "::error file=$file::$($parseErrors[0].Message)"
        foreach ($problem in $parseErrors) {
            Write-Host ("  {0} (línea {1})" -f $problem.Message, $problem.Extent.StartLineNumber)
        }
    }
}

if ($failed -gt 0) {
    Write-Host "PowerShell: $failed archivo(s) con errores de sintaxis."
    exit 1
}

Write-Host "PowerShell: $($files.Count) archivo(s) sin errores de sintaxis."
exit 0

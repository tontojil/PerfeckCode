:; [ $# -ge 1 ] || exit 0 # sin script: nada que hacer
:; case "$0" in */*|*\\*) SCRIPT_DIR="${0%[/\\]*}" ;; *) SCRIPT_DIR="." ;; esac # dir propio del despachador
:; HOOKS_DIR="$SCRIPT_DIR/../hooks" # hooks hermano de scripts/
:; INTERP=""; SCRIPT=""; while [ $# -gt 0 ]; do case "$1" in *.sh|*.py) SCRIPT="$1"; shift; break ;; *) INTERP="$INTERP $1"; shift ;; esac; done # interprete opcional antes del script
:; [ -n "$SCRIPT" ] || { echo "run-hook.cmd: falta un script .sh o .py en los argumentos" >&2; exit 1; } # fail-loud
:; case "$SCRIPT" in */*|*\\*) SCRIPT_PATH="$SCRIPT" ;; *) SCRIPT_PATH="$HOOKS_DIR/$SCRIPT" ;; esac # nombre corto: dir hooks hermano
:; [ -f "$SCRIPT_PATH" ] || { echo "run-hook.cmd: no existe el script $SCRIPT_PATH" >&2; exit 127; } # fail-loud
:; if [ -n "$INTERP" ]; then exec $INTERP "$SCRIPT_PATH" "$@"; fi #shellcheck disable=SC2086 # py -3 son dos palabras
:; case "$SCRIPT" in *.py) if command -v python3 >/dev/null 2>&1; then exec python3 "$SCRIPT_PATH" "$@"; elif command -v python >/dev/null 2>&1; then exec python "$SCRIPT_PATH" "$@"; elif command -v py >/dev/null 2>&1; then exec py -3 "$SCRIPT_PATH" "$@"; else echo "run-hook.cmd: hook Python sin interprete (python3, python o py en PATH)" >&2; exit 1; fi ;; esac # misma precedencia que installer.DefaultPythonProbe
:; if [ -n "${BASH:-}" ]; then exec "$BASH" "$SCRIPT_PATH" "$@"; elif command -v bash >/dev/null 2>&1; then exec bash "$SCRIPT_PATH" "$@"; elif command -v zsh >/dev/null 2>&1; then exec zsh "$SCRIPT_PATH" "$@"; elif command -v sh >/dev/null 2>&1; then exec sh "$SCRIPT_PATH" "$@"; elif [ -x /bin/sh ]; then exec /bin/sh "$SCRIPT_PATH" "$@"; else echo "run-hook.cmd: no hay shell POSIX disponible" >&2; exit 1; fi # BASH -> bash -> zsh -> sh -> /bin/sh
@echo off
REM run-hook.cmd: despachador poliglota cmd/bash de los hooks de PerfeckCode (T4).
REM Adaptado del patron MIT de obra/superpowers (hooks/run-hook.cmd, docs/windows/
REM polyglot-hooks.md). El prologo ":;" de arriba es POSIX-sh valido: en Linux y
REM macOS la propia linea de comandos del harness interpreta este archivo como
REM script y exec el hook antes de llegar a "@echo off"; en Windows cmd.exe trata
REM esas lineas como etiquetas y corre el bloque batch de abajo.
REM
REM Uso: run-hook.cmd [palabras-del-interprete] <script.sh|.py> [args del script]
REM   - Nombre corto (sin barras): se resuelve contra <dir-del-despachador>/../hooks.
REM   - Ruta con barras: se usa tal cual (asi lo prueban los tests fuera del repo).
REM   - Interprete opcional ANTES del script: el hook Python de la plantilla llega
REM     como "run-hook.cmd {{PERFECKCODE_PYTHON}} handoff-session-start.py", donde
REM     {{PERFECKCODE_PYTHON}} es "python3", "python" o "py -3". El interprete va
REM     DETRAS del despachador (nunca delante: python3 run-hook.cmd haria que
REM     Python intentara interpretar el .cmd).
REM   - Sin interprete: .py usa python3 -> python -> py -3 (misma precedencia que
REM     installer.DefaultPythonProbe); el resto usa un shell POSIX.
REM
REM Descubrimiento de bash en Windows (rechaza los shims de WSL, que fallan cuando
REM no hay distro Linux): ubicaciones estandar de Git for Windows, install per-user
REM en %LOCALAPPDATA%, y "where.exe $PATH:bash" llamado por ruta completa para que
REM ni where ni bash salgan del dir actual; se descartan coincidencias sin
REM extension y los lanzadores de System32, Sysnative y WindowsApps.
REM
REM S10: si no hay shell o interprete, el despachador avisa en stderr y sale 1
REM (nunca exit 0 en silencio): un guardia PreToolUse que no corre NO es un
REM guardia que pasa.

if "%~1"=="" (
    echo run-hook.cmd: falta un script .sh o .py en los argumentos >&2
    exit /b 1
)

setlocal
set "HOOKS_DIR=%~dp0..\hooks\"
set "SCRIPT="
set "INTERP="

:parse
if "%~1"=="" goto no_script
if /i "%~x1"==".sh" goto got_script
if /i "%~x1"==".py" goto got_script
if defined INTERP (set "INTERP=%INTERP% %~1") else set "INTERP=%~1"
shift
goto parse

:no_script
echo run-hook.cmd: el comando no declara un script .sh o .py >&2
exit /b 1

:got_script
set "SCRIPT=%~1"
shift
REM Nombre corto (sin barras): se resuelve contra el dir hooks hermano.
set "SCRIPT_PATH=%SCRIPT%"
if "%SCRIPT%"=="%SCRIPT:\=%" if "%SCRIPT%"=="%SCRIPT:/=%" set "SCRIPT_PATH=%HOOKS_DIR%%SCRIPT%"
if not exist "%SCRIPT_PATH%" (
    echo run-hook.cmd: no existe el script %SCRIPT_PATH% >&2
    exit /b 127
)
REM Interprete explicito ({{PERFECKCODE_PYTHON}} renderizado): se respeta tal
REM cual, salvo python3/python sueltos, que se re-resuelven con el
REM descubrimiento filtrado de abajo para no caer en el alias de Microsoft
REM Store (WindowsApps); si no hay interprete real, se ejecuta el token
REM pedido tal cual y el fallo es alto (nunca silencio).
if defined INTERP goto run_interp
REM .py sin interprete: precedencia python3 -> python -> py -3.
if /i "%SCRIPT:~-3%"==".py" goto find_python

:find_bash
set "BASH_EXE="
if exist "C:\Program Files\Git\bin\bash.exe" set "BASH_EXE=C:\Program Files\Git\bin\bash.exe"
if not defined BASH_EXE if exist "C:\Program Files (x86)\Git\bin\bash.exe" set "BASH_EXE=C:\Program Files (x86)\Git\bin\bash.exe"
if not defined BASH_EXE if defined LOCALAPPDATA if exist "%LOCALAPPDATA%\Programs\Git\bin\bash.exe" set "BASH_EXE=%LOCALAPPDATA%\Programs\Git\bin\bash.exe"
if not defined BASH_EXE if defined SystemRoot for /f "delims=" %%B in ('"%SystemRoot%\System32\where.exe" $PATH:bash 2^>nul') do if not defined BASH_EXE if not "%%~xB"=="" if /i not "%%~dpB"=="%SystemRoot%\System32\" if /i not "%%~dpB"=="%SystemRoot%\Sysnative\" if /i not "%%~dpB"=="%LOCALAPPDATA%\Microsoft\WindowsApps\" set "BASH_EXE=%%B"
if not defined BASH_EXE (
    echo run-hook.cmd: no se encontro un bash real; los hooks no corren sin el, instale Git for Windows >&2
    exit /b 1
)
"%BASH_EXE%" "%SCRIPT_PATH%" %2 %3 %4 %5 %6 %7 %8 %9
exit /b %ERRORLEVEL%

:run_interp
if /i "%INTERP%"=="python3" goto find_python
if /i "%INTERP%"=="python" goto find_python
:run_plain
%INTERP% "%SCRIPT_PATH%" %2 %3 %4 %5 %6 %7 %8 %9
exit /b %ERRORLEVEL%

:find_python
set "PYEXE="
if defined SystemRoot for /f "delims=" %%P in ('"%SystemRoot%\System32\where.exe" $PATH:python3 2^>nul') do if not defined PYEXE if not "%%~xP"=="" if /i not "%%~dpP"=="%SystemRoot%\System32\" if /i not "%%~dpP"=="%LOCALAPPDATA%\Microsoft\WindowsApps\" set "PYEXE=%%P"
if not defined PYEXE if defined SystemRoot for /f "delims=" %%P in ('"%SystemRoot%\System32\where.exe" $PATH:python 2^>nul') do if not defined PYEXE if not "%%~xP"=="" if /i not "%%~dpP"=="%SystemRoot%\System32\" if /i not "%%~dpP"=="%LOCALAPPDATA%\Microsoft\WindowsApps\" set "PYEXE=%%P"
if not defined PYEXE (
    py -3 --version >nul 2>&1 && set "PYEXE=py -3"
)
if defined PYEXE goto run_py
REM Sin interprete real en el descubrimiento: si la plantilla pidio uno
REM (python3/python) se respeta tal cual; si no habia interprete, aviso alto.
if defined INTERP goto run_plain
echo run-hook.cmd: hook Python sin interprete; instale python3, python o py en PATH >&2
exit /b 1

:run_py
%PYEXE% "%SCRIPT_PATH%" %2 %3 %4 %5 %6 %7 %8 %9
exit /b %ERRORLEVEL%

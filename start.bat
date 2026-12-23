@echo off
rem Switch the console to UTF-8. Otherwise the non-ASCII text in this file breaks on a GBK terminal.
chcp 65001 >nul 2>&1
rem ARTEX daemon start script (Windows)
rem
rem Usage:
rem   start.bat                  run in the foreground (Ctrl-C to stop)
rem   start.bat -addr :9000      extra arguments are passed to artex as is
rem
rem This script does one thing: run artex.exe, and decide from the exit code whether to start it again.
rem
rem   0      user stopped it normally  -> end the loop
rem   75     program asked for a restart -> run again immediately (the UI clicked "one-click update" or "rollback")
rem   other  abnormal exit            -> retry after a backoff (1->2->4… capped at 60s)
rem
rem Download, SHA256 checksum verification and swapping the binary are not done here; artex handles
rem them itself on startup (the selfupdate package), and this script stays simple. See the header of
rem start.sh for the details.

setlocal enabledelayedexpansion
cd /d "%~dp0"

set "BIN=artex.exe"
if not exist "%BIN%" (
	echo [artex] executable not found: %BIN% 1>&2
	exit /b 1
)

set "RESTART_CODE=75"
set "MAX_DELAY=60"
set /a delay=1

:loop
"%BIN%" %*
set "code=!ERRORLEVEL!"

if "!code!"=="0" (
	echo [artex] exited normally
	exit /b 0
)

if "!code!"=="%RESTART_CODE%" (
	rem An update or rollback is staged. Restarting lets artex finish swapping the version on startup.
	echo [artex] restart requested: applying the new version…
	set /a delay=1
	goto loop
)

echo [artex] abnormal exit ^(code=!code!^), restarting in !delay!s 1>&2
rem timeout fails on a redirected console, so ping stands in for the delay (N seconds needs N+1 pings).
set /a pings=!delay!+1
ping -n !pings! 127.0.0.1 >nul 2>&1
set /a delay=!delay!*2
if !delay! gtr %MAX_DELAY% set /a delay=%MAX_DELAY%
goto loop

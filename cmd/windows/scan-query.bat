@echo off
setlocal DisableDelayedExpansion

if "%~1"=="" (
    echo Usage: %~nx0 "query" 1>&2
    exit /b 1
)

set "AYANDICT_QUERY=%~1"
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0scan-query.ps1"
exit /b %ERRORLEVEL%

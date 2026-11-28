@echo off
setlocal EnableExtensions DisableDelayedExpansion
title GOAL Chain - Operator Client Preview
set "GOAL_PACKAGE=%~dp0"
if not defined LOCALAPPDATA (
  echo ERROR: LOCALAPPDATA is unavailable. Do not create a wallet here.
  pause
  exit /b 1
)
powershell.exe -NoProfile -Command "$ErrorActionPreference='Stop'; $root=$env:GOAL_PACKAGE; $manifest=Get-Content -LiteralPath (Join-Path $root 'release.json') -Raw | ConvertFrom-Json; $hash=(Get-FileHash -LiteralPath (Join-Path $root 'goalchaind.exe') -Algorithm SHA256).Hash.ToLowerInvariant(); if ($hash -ne $manifest.files.'goalchaind.exe') { throw 'Executable checksum mismatch' }"
if errorlevel 1 (
  echo ERROR: Executable verification failed. Nothing was started.
  pause
  exit /b 1
)
set "GOAL_BIN=%~dp0goalchaind.exe"
set "GOAL_HOME=%LOCALAPPDATA%\GoalChain\Operator"
if not exist "%GOAL_HOME%" mkdir "%GOAL_HOME%"
if not exist "%GOAL_HOME%" (
  echo ERROR: Could not create the private operator directory.
  pause
  exit /b 1
)
cd /d "%GOAL_HOME%"
if errorlevel 1 exit /b 1
echo GOAL Chain operator client - Windows x64 preview
echo No wallet is created automatically. Read README.md first.
echo Never share recovery words, passwords or private-key files.
echo Use only --keyring-backend file for real operator accounts.
echo Do not use --keyring-backend test.
echo.
echo Client path: "%GOAL_BIN%"
echo Local keyring home: "%GOAL_HOME%"
echo.
echo Checking the public help screen. No keys are generated:
"%GOAL_BIN%" keys --help
if errorlevel 1 (
  echo ERROR: Client startup failed. Do not create keys.
  pause
  exit /b 1
)
echo.
echo Help loaded. Actual password entry, recovery and signing must still be tested.
echo This package is NOT an approved mainnet release.
echo.
cmd.exe /K

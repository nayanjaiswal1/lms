@echo off
REM Self-elevating launcher for compact-wsl-disks.ps1. Double-click, approve the UAC prompt.
setlocal
net session >nul 2>&1
if %errorlevel% neq 0 (
  powershell -NoProfile -Command "Start-Process -FilePath '%~f0' -Verb RunAs"
  exit /b
)
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0compact-wsl-disks.ps1"
echo.
pause

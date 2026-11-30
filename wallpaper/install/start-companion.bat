@echo off
setlocal
cd /d "%~dp0"
if not exist "go-homepage-companion.exe" (
  echo 找不到 go-homepage-companion.exe
  pause
  exit /b 1
)
go-homepage-companion.exe
pause

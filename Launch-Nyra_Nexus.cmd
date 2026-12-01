@echo off
cd /d "%~dp0"
where py >nul 2>nul
if errorlevel 1 goto python
py -3 -m nexus.console %*
exit /b %errorlevel%
:python
where python >nul 2>nul
if errorlevel 1 (
  echo Install Python 3.11 or later from python.org, or use the packaged Nyra_Nexus.exe.
  pause
  exit /b 1
)
python -m nexus.console %*
exit /b %errorlevel%

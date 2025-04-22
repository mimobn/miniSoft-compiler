@echo off
cd /d "%~dp0"
go build -o minisoft.exe .
exit /b %errorlevel%

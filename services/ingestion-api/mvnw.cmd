@REM Maven Wrapper (script-only) for Windows. See mvnw for details.
@echo off
setlocal
set "MAVEN_PROJECTBASEDIR=%~dp0"
if "%MAVEN_PROJECTBASEDIR:~-1%"=="\" set "MAVEN_PROJECTBASEDIR=%MAVEN_PROJECTBASEDIR:~0,-1%"
for /f "usebackq delims=" %%H in (`powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0.mvn\wrapper\mvnw.ps1"`) do set "MVNW_HOME=%%H"
if not defined MVNW_HOME exit /b 1
"%MVNW_HOME%\bin\mvn.cmd" %*

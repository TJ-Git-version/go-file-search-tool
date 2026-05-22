@echo off
REM Release script for Windows
REM Usage: release.bat v1.0.0 "Release notes"

setlocal enabledelayedexpansion

set VERSION=%1
set NOTES=%2

if "%VERSION%"=="" (
    echo Usage: release.bat [version] [notes]
    echo Example: release.bat v1.0.0 "First release"
    exit /b 1
)

gh auth status >nul 2>&1
if errorlevel 1 (
    echo Please login to GitHub first: gh auth login
    exit /b 1
)

del /q file-search-* 2>nul

echo Building Linux version...
set GOOS=linux
set GOARCH=amd64
go build -ldflags="-s -w" -o file-search-linux-amd64 main.go

echo Building Windows version...
set GOOS=windows
set GOARCH=amd64
go build -ldflags="-s -w" -o file-search-windows-amd64.exe main.go

echo Building macOS version...
set GOOS=darwin
set GOARCH=amd64
go build -ldflags="-s -w" -o file-search-darwin-amd64 main.go
set GOARCH=arm64
go build -ldflags="-s -w" -o file-search-darwin-arm64 main.go

echo Creating Release...
if "%NOTES%"=="" (
    set NOTES=New release
)

gh release create %VERSION% --title "File Search Tool %VERSION%" --notes "%NOTES%" file-search-linux-amd64 file-search-windows-amd64.exe file-search-darwin-amd64 file-search-darwin-arm64

del /q file-search-*

echo Done!
pause
@echo off
echo Building WinRecorder...
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -ldflags="-s -w -H windowsgui" -o winrecorder.exe .
if %errorlevel% equ 0 (
    echo Build successful: winrecorder.exe
) else (
    echo Build failed!
    exit /b 1
)

@echo off
echo Building Desktop Panel...
set GOPROXY=https://goproxy.cn,direct
go mod tidy
go build -ldflags="-s -w -H windowsgui" -o panel.exe .
echo Done! Run panel.exe to start.
pause

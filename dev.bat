@echo off

if exist bin\devtool.exe (
	bin\devtool.exe %*
) else (
	go run cmd\devtool\main.go %*
)
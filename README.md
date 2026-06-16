# qpaste

A simple CLI tool to upload text files or stdin to online pastebins. Available backends: 'debian', 'pasters', 'moe', 'httpbin'

## Usage on Linux

```bash
# Build
go build main.go

# Upload a file
./qpaste --target=pasters file.txt

# Pipe from stdin
cat file.txt | ./qpaste --target=moe
```

## How to run it in PowerShell

Once you move the qpaste.exe file over to a Windows 11 machine, open PowerShell and use it exactly like this:
Pass a file directly:
```PowerShell

.\qpaste.exe --target=pasters .\file.txt
```
Pipe content via Stdin:
```PowerShell

Get-Content .\file.txt | .\qpaste.exe --target=moe
```
(Note: cat also works in PowerShell because it is a built-in alias for Get-Content)

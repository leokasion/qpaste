# qpaste

A simple CLI tool to upload text files or stdin to online pastebins. Available backends: 'debian', 'pasters', 'moe', 'httpbin'

## Usage

```bash
# Build
go build main.go

# Upload a file
./qpaste --target=pasters file.txt

# Pipe from stdin
cat file.txt | ./qpaste --target=moe

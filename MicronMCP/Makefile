# Build MicronMCP and place its executable with MicronCLI.
# Run from the repository root with: make -C MicronMCP build

.PHONY: build

build:
	@powershell -NoProfile -Command "$$ErrorActionPreference = 'Stop'; $$root = $$PWD; $$binDir = Join-Path $$root '..\Builds\MicronCLI\EXE\bin'; $$binary = Join-Path $$binDir 'micronmcp.exe'; New-Item -ItemType Directory -Force -Path $$binDir | Out-Null; & go build -o $$binary ."
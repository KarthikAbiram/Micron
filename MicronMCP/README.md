# MicronMCP

MicronMCP exposes configured Micron gRPC commands as MCP tools over stdio. Each tool's input schema is declared in an external JSON file. When called, the tool arguments are JSON-encoded and sent as the gRPC `MessageRequest.payload`; its configured command is sent as `MessageRequest.command`.

## Configure

Copy `config.example.json` to `config.json` and set the service address, timeout, and tools. Each tool needs a unique `name`, a gRPC `command`, and an `inputSchema` JSON Schema whose top-level type is `object`. The properties in that schema define the JSON payload accepted by the tool. A tool call with arguments such as `{"caller":"assistant"}` sends that exact object as JSON text in the gRPC payload.

The gRPC address can be overridden with the `-grpc-address` flag. The default configuration path is `config.json`.

## Run

From this directory:

```powershell
go run . -config config.json
```

The server uses MCP stdio transport, so configure it as a stdio MCP server in your MCP client. Keep standard output reserved for MCP messages; diagnostics are written to standard error.

## Build Windows Executable

From the repository root, build the server as a Windows `.exe`:

```makefile
make -C MicronMCP build
```

This writes `micronmcp.exe` to `Builds/MicronCLI/EXE/bin`.

The executable uses the same configuration argument as `go run`:

```powershell
..\Builds\MicronCLI\EXE\bin\micronmcp.exe -config config.json
```

Run the command from the `MicronMCP` directory. To configure it in an MCP client, use the executable path as the stdio command and `-config config.json` as its arguments. Set the working directory to this directory, or provide an absolute path to the config file.

The module uses the existing gRPC client package from `../MicronCLI/Source/library/grpcclient`, matching this repository's directory layout.
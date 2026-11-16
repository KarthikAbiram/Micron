# MicronMCP

MicronMCP exposes configured Micron gRPC commands as MCP tools over stdio. Each tool's input schema is declared in an external JSON file. When called, the tool arguments are JSON-encoded and sent as the gRPC `MessageRequest.payload`; its configured command is sent as `MessageRequest.command`.

## Configure

Copy `config.example.json` to `config.json` and configure the tools. Each tool needs a unique `name`, a gRPC `command`, and an `inputSchema` JSON Schema whose top-level type is `object`. By default, the tool sends the full argument object as JSON and returns a JSON-formatted reply. The `timeoutSeconds` config value controls individual gRPC tool calls.

To send a string as the gRPC payload and return the reply payload as plain text, set `"inputType": "string"` and provide an object schema with exactly one required string property. MCP tool arguments must have an object schema, so callers provide that property in an object:

```json
{
  "inputType": "string",
  "inputSchema": {
    "type": "object",
    "properties": {
      "text": { "type": "string" }
    },
    "required": ["text"]
  }
}
```

Pass `-network` and `-service-id` to select the Micron service. MicronMCP queries micronCLI for its gRPC connection address and retries every 100 ms until it is available. The `-timeout` flag sets the maximum discovery wait and defaults to `30s`. The default configuration path is `config.json`.

## Run

From this directory:

```powershell
go run . -config config.json -network mynetwork -service-id myservice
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
..\Builds\MicronCLI\EXE\bin\micronmcp.exe -config config.json -network mynetwork -service-id myservice
```

Run the command from the `MicronMCP` directory. To configure it in an MCP client, use the executable path as the stdio command and include `-config config.json`, `-network mynetwork`, and `-service-id myservice` in its arguments. Optionally add `-timeout 45s` to change the connection discovery wait. Set the working directory to this directory, or provide an absolute path to the config file.

The module uses the existing gRPC client package from `../MicronCLI/Source/library/grpcclient`, matching this repository's directory layout.
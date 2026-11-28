# mcp-registry

mcp-registry is a local, read-only MCP server for deterministic, size-bounded analysis of Go runtime profiles and goroutine dumps. It parses pprof data in process and returns structured results for an AI agent to interpret.

## Scope

mcp-registry does not attach to processes, invoke `go tool pprof`, control applications, or diagnose performance issues automatically. Optional Leoxy integration fetches only allowlisted pprof endpoints from one operator-configured origin.

## Build and run

Requires Go 1.27 or newer.

```sh
go build ./cmd/mcp-registry
./mcp-registry -max-file-bytes 67108864 -max-decoded-bytes 268435456 -store-bytes 67108864
```

The server uses stdio for MCP and writes logs to stderr. Paths supplied to tools are local paths readable by the server process.

To enable direct profile capture from Leoxy, configure its origin at startup:

```sh
./mcp-registry -leoxy-pprof-url http://127.0.0.1:80
```

This registers `capture_leoxy_profile`. It follows no redirects and applies the configured file and decoded-byte limits. Enable Leoxy pprof with `LEOXY_PPROF=true`; allow mcp-registry's source address through Leoxy's `server.security.internal_cidrs`. In Docker Compose, use the Leoxy service name and allow the Compose network CIDR.

Capture a heap profile with `kind: "heap"`, then pass the returned `profile_id` to `top`. Capture a CPU profile with `kind: "profile"` and optional `seconds` from 1 to 60 (default 30). Capture two profiles and pass their IDs to `diff_profiles`.

## Threat model

Input files and fetched profiles may be malformed, oversized, compressed expansion bombs, or contain hostile strings. Reads and gzip decompression are bounded; parsing is in process; returned lists and strings have explicit caps; all analysis can be cancelled through request context. Profile names and paths are returned only as data fields. The server never executes profile content or modifies files. Network access is disabled unless a Leoxy origin is explicitly configured. The local user controls which paths the MCP process can read, so configure the MCP client with an appropriately restricted operating-system account and filesystem permissions.

The profile store is in memory with a fixed byte budget and evicts least-recently-used entries. IDs are random and process-local. Stdio is the only transport.

## Tools

See [docs/tools.md](docs/tools.md) for schemas, defaults, limits, and examples. See [docs/survey.md](docs/survey.md) for related projects and differentiation.

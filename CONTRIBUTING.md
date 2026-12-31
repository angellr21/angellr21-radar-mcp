# Contributing to `angellr21-radar-mcp`

Contributions improving client integration examples (Go, TypeScript, Python, n8n, Cursor, Claude Desktop) and schema validation are welcome.

## Guidelines
- Never commit real `a21_live_...` API keys or tenant payloads.
- Keep `server.json` valid JSON matching the official MCP Registry schema.
- Run `go vet ./...` and `go build ./...` inside `examples/go-mcp-client` before opening a pull request.

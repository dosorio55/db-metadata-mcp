# db-metadata-mcp

Read-only MCP server for PostgreSQL schema metadata over stdio.

## Safety model

- Read-only metadata only.
- No arbitrary SQL input.
- No row data output.
- System schemas stay excluded from broad listings.
- Schema/table inputs must be validated before DB access.
- Metadata queries must use bounded timeouts.
- Only allowlisted schemas are exposed.

## Available tools

- `list_schemas`
- `list_tables`
- `describe_table`
- `get_table_relationships`

## Non-goals

- Executing SQL.
- Returning table rows.
- Applying schema changes.
- Supporting non-PostgreSQL databases in v1.

## Local setup

1. Copy `.env-example` to `.env`.
2. Set `DB_URL` to a PostgreSQL connection string with read-only catalog access.
3. Set `DB_SCHEMA_ALLOWLIST` to `*` or a comma-separated schema list.
4. Optionally set `MCP_SERVER_NAME`, `DB_MAX_QUERY_TIMEOUT_MS`, and `LOG_LEVEL`.

`DB_SCHEMA_ALLOWLIST` is required. `*` means all visible non-system schemas.

## Run

Run from the repo root:

```bash
go run ./cmd/db-metadata-mcp
```

Build a binary:

```bash
go build -o bin/db-metadata-mcp ./cmd/db-metadata-mcp
./bin/db-metadata-mcp
```

## MCP client config example

```json
{
  "mcpServers": {
    "db-metadata-mcp": {
      "command": "go",
      "args": ["run", "./cmd/db-metadata-mcp"],
      "env": {
        "DB_URL": "postgres://user:password@host:5432/dbname?sslmode=require",
        "DB_SCHEMA_ALLOWLIST": "public,app",
        "MCP_SERVER_NAME": "db-metadata-mcp",
        "DB_MAX_QUERY_TIMEOUT_MS": "3000"
      }
    }
  }
}
```

## Tool behavior

- `list_schemas`: returns allowed non-system schemas.
- `list_tables`: requires `schema` and returns tables/views in that schema.
- `describe_table`: requires `schema` and `table` and returns normalized table metadata.
- `get_table_relationships`: requires `schema` and `table` and returns foreign-key relationships.

## Notes

- Transport: `github.com/modelcontextprotocol/go-sdk` stdio server.
- Database driver: `github.com/jackc/pgx/v5/pgxpool`.
- `.env` is ignored; `.env-example` stays committed.
- `weather/` remains out of the root app surface.

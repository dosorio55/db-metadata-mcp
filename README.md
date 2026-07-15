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
- Database connection URLs are configuration-only and are never exposed through MCP tools.

## Available tools

- `list_databases`
- `list_schemas`
- `list_tables`
- `describe_table`
- `get_table_relationships`

## Non-goals

- Executing SQL.
- Returning table rows.
- Applying schema changes.
- Supporting non-PostgreSQL databases in v1.
- Cross-database relationship discovery.

## Local setup

1. Copy `db-metadata-mcp.json.example` next to the built executable as `db-metadata-mcp.json`.
2. Restrict the config to its owner with `chmod 600 db-metadata-mcp.json` on systems with Unix permission bits.
3. Set each database `url` to a PostgreSQL connection string with read-only catalog access.
4. Set each database `schemaAllowlist` to `["*"]` or a list of schema names.
5. Set `serverName`, `logLevel`, and `maxQueryTimeoutMs` in the JSON file.

Each database `name` must be unique and safe for MCP input. `"*"` means all visible non-system schemas.

## Demo database with Docker

If you just want to try the MCP against a dummy PostgreSQL catalog, this repo includes a seeded local database.

Start it:

```bash
docker compose up -d db
```

Check that it is running:

```bash
docker compose ps
```

The container seeds an `app` schema with:

- `app.authors`
- `app.books`
- `app.reviews`

## Inspect the database from the terminal

Use `psql` against the local Dockerized PostgreSQL instance:

```bash
psql "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable"
```

Useful `psql` commands once connected:

- List schemas: `\dn`
- List tables in all visible schemas: `\dt`
- List tables in `app`: `\dt app.*`
- Describe a table: `\d app.books`
- Show rows from a table: `SELECT * FROM app.books;`
- Exit `psql`: `\q`

You can also run one-off commands without entering the interactive shell:

```bash
psql "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable" -c "\dn"
psql "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable" -c "\dt app.*"
psql "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable" -c "SELECT * FROM app.reviews;"
```

Stop and remove it later with:

```bash
docker compose down -v
```

If you only want to stop the container and keep the data volume:

```bash
docker compose stop db
```

Start it again later with:

```bash
docker compose start db
```

## Run

Build a binary and place `db-metadata-mcp.json` next to it:

```bash
go build -o bin/db-metadata-mcp ./cmd/db-metadata-mcp
cp db-metadata-mcp.json.example bin/db-metadata-mcp.json
chmod 600 bin/db-metadata-mcp.json
./bin/db-metadata-mcp
```

For the seeded demo DB in Docker, use:

```bash
go build -o bin/db-metadata-mcp ./cmd/db-metadata-mcp
cp db-metadata-mcp.json.example bin/db-metadata-mcp.json
chmod 600 bin/db-metadata-mcp.json
./bin/db-metadata-mcp
```

## MCP client config example

After the demo DB is running and the binary is built, point your MCP client at the local binary.

Example:

```json
{
  "mcpServers": {
    "db-metadata-mcp-demo": {
      "type": "local",
      "command": [
        "/absolute/path/to/db-metadata-mcp/bin/db-metadata-mcp"
      ]
    }
  }
}
```

Once connected, try these tools against the seeded schema:

- `list_databases`
- `list_schemas` with `database=demo`
- `list_tables` with `database=demo`, `schema=app`
- `describe_table` with `database=demo`, `schema=app`, `table=books`
- `get_table_relationships` with `database=demo`, `schema=app`, `table=reviews`

## Tool behavior

- `list_databases`: returns `{ "databases": [{ "name": "...", "description": "..." }] }` and never returns URLs.
- `list_schemas`: requires `database` and returns `{ "schemas": [...] }` for allowed non-system schemas.
- `list_tables`: requires `database` and `schema` and returns `{ "tables": [...] }` for tables/views in that schema.
- `describe_table`: requires `database`, `schema`, and `table` and returns normalized table metadata.
- `get_table_relationships`: requires `database`, `schema`, and `table` and returns `{ "relationships": [...] }` for same-database foreign-key relationships.

## Notes

- Transport: `github.com/modelcontextprotocol/go-sdk` stdio server.
- Database driver: `github.com/jackc/pgx/v5/pgxpool`.
- `db-metadata-mcp.json` is ignored; `db-metadata-mcp.json.example` stays committed.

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

Run from the repo root:

```bash
go run ./cmd/db-metadata-mcp
```

Build a binary:

```bash
go build -o bin/db-metadata-mcp ./cmd/db-metadata-mcp
./bin/db-metadata-mcp
```

For the seeded demo DB in Docker, use:

```bash
cp .env.demo .env
go build -o bin/db-metadata-mcp ./cmd/db-metadata-mcp
./bin/db-metadata-mcp
```

## MCP client config example

After the demo DB is running and the binary is built, point your MCP client at the local binary.

Example:

```json
{
  "mcpServers": {
    "db-metadata-mcp-demo": {
      "command": "/absolute/path/to/db-model-access/bin/db-metadata-mcp",
      "env": {
        "DB_URL": "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable",
        "DB_SCHEMA_ALLOWLIST": "app",
        "MCP_SERVER_NAME": "db-metadata-mcp-demo",
        "DB_MAX_QUERY_TIMEOUT_MS": "3000"
      }
    }
  }
}
```

Once connected, try these tools against the seeded schema:

- `list_schemas`
- `list_tables` with `schema=app`
- `describe_table` with `schema=app`, `table=books`
- `get_table_relationships` with `schema=app`, `table=reviews`

## Tool behavior

- `list_schemas`: returns `{ "schemas": [...] }` for allowed non-system schemas.
- `list_tables`: requires `schema` and returns `{ "tables": [...] }` for tables/views in that schema.
- `describe_table`: requires `schema` and `table` and returns normalized table metadata.
- `get_table_relationships`: requires `schema` and `table` and returns `{ "relationships": [...] }` for foreign-key relationships.

## Notes

- Transport: `github.com/modelcontextprotocol/go-sdk` stdio server.
- Database driver: `github.com/jackc/pgx/v5/pgxpool`.
- `.env` is ignored; `.env-example` stays committed.
- `weather/` remains out of the root app surface.

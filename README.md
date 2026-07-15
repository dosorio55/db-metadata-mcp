# db-metadata-mcp

Read-only MCP server for registered PostgreSQL schema metadata over stdio.

## Safety model

- Read-only metadata only.
- No arbitrary SQL input.
- No row data output.
- System schemas stay excluded from broad listings.
- Schema/table inputs must be validated before DB access.
- Metadata queries must use bounded timeouts.
- Only schemas allowlisted per registered database are exposed.
- MCP-facing outputs never include connection strings.

## Available tools

- `list_schemas`
- `list_tables`
- `describe_table`
- `get_table_relationships`
- `list_registered_databases`
- `list_mounted_databases`
- `mount_database`
- `unmount_database`

## Non-goals

- Executing SQL.
- Returning table rows.
- Applying schema changes.
- Supporting non-PostgreSQL databases in v1.

## Local setup

1. Use `.env-example` as a reference for required variables.
2. Export `DB_MODEL_ACCESS_STORE` in your shell or set it in your MCP client `env`.
3. Populate that SQLite store with one or more rows in `registered_databases`.
4. Optionally set `MCP_SERVER_NAME`, `DB_MAX_QUERY_TIMEOUT_MS`, `DB_DEFAULT_MAX_CONNS`, and `LOG_LEVEL`.

The MCP process reads the SQLite registry only. Registry writes and schema creation are owned by the external manager.
MCP opens an existing SQLite registry in read-only mode. The `registered_databases` table must already exist before startup.
Legacy `DB_URL` and `DB_SCHEMA_ALLOWLIST` startup configuration is deprecated and is not the default path.

## Demo registry store

If you want to try the MCP against the seeded Docker PostgreSQL instance before the external registry manager exists, create a local SQLite registry file and insert one record:

```bash
sqlite3 "/absolute/path/to/db-model-access.sqlite" <<'SQL'
CREATE TABLE IF NOT EXISTS registered_databases (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  aliases_json TEXT NOT NULL DEFAULT '[]',
  description TEXT NOT NULL DEFAULT '',
  driver TEXT NOT NULL,
  connection_url TEXT NOT NULL,
  schema_allowlist TEXT NOT NULL,
  enabled INTEGER NOT NULL DEFAULT 1,
  hidden INTEGER NOT NULL DEFAULT 0,
  mount_on_startup INTEGER NOT NULL DEFAULT 0,
  max_conns INTEGER NOT NULL DEFAULT 0
);
INSERT OR REPLACE INTO registered_databases (
  id,
  name,
  aliases_json,
  description,
  driver,
  connection_url,
  schema_allowlist,
  enabled,
  hidden,
  mount_on_startup,
  max_conns
) VALUES (
  'demo-postgres',
  'Demo Postgres',
  '["demo"]',
  'Seeded local PostgreSQL catalog',
  'postgres',
  'postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable',
  'app',
  1,
  0,
  1,
  4
);
SQL
```

Set `DB_MODEL_ACCESS_STORE` to that SQLite file path before starting MCP. Because `mount_on_startup=1` above, MCP will try to mount the demo database during startup.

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

For the seeded demo DB in Docker, create the registry row above, then export the required vars before running the binary:

```bash
export DB_MODEL_ACCESS_STORE="/absolute/path/to/db-model-access.sqlite"
go build -o bin/db-metadata-mcp ./cmd/db-metadata-mcp
./bin/db-metadata-mcp
```

## MCP client config example

After the demo DB is running and the binary is built, point your MCP client at the local binary and set the same variables in the client process environment.

Example:

```json
{
  "mcpServers": {
    "db-metadata-mcp-demo": {
      "command": "/absolute/path/to/db-model-access/bin/db-metadata-mcp",
      "env": {
        "DB_MODEL_ACCESS_STORE": "/absolute/path/to/db-model-access.sqlite",
		"MCP_SERVER_NAME": "db-metadata-mcp-demo",
		"DB_MAX_QUERY_TIMEOUT_MS": "3000",
		"DB_DEFAULT_MAX_CONNS": "4"
      }
    }
  }
}
```

Once connected, try these tools against the seeded schema:

- `list_registered_databases`
- `list_mounted_databases`
- `mount_database` with `db_id=<registered id>`
- `list_schemas` with `db_id=<registered id>`
- `list_tables` with `db_id=<registered id>`, `schema=app`
- `describe_table` with `db_id=<registered id>`, `schema=app`, `table=books`
- `get_table_relationships` with `db_id=<registered id>`, `schema=app`, `table=reviews`

## Tool behavior

- `list_registered_databases`: returns `{ "databases": [...] }` without connection URLs.
- `list_mounted_databases`: returns `{ "databases": [...] }` for in-memory mounted repositories.
- `mount_database`: requires `db_id`; unsupported drivers return explicit errors and do not mount.
- `unmount_database`: requires `db_id`; removes only runtime mount state.
- `list_schemas`: requires `db_id` and returns `{ "schemas": [...] }` for allowed non-system schemas.
- `list_tables`: requires `db_id` and `schema` and returns `{ "tables": [...] }`.
- `describe_table`: requires `db_id`, `schema`, and `table` and returns normalized table metadata.
- `get_table_relationships`: requires `db_id`, `schema`, and `table` and returns `{ "relationships": [...] }`.

Startup mounts are best effort. Per-database mount failures remain visible in runtime mount status and do not crash MCP startup.
Metadata tools are unavailable until the requested `db_id` is mounted, either at startup or via `mount_database`.

## Notes

- Transport: `github.com/modelcontextprotocol/go-sdk` stdio server.
- Database driver: `github.com/jackc/pgx/v5/pgxpool`.
- `.env` is ignored; `.env-example` stays committed.
- `weather/` remains out of the root app surface.

---
title: The dbimp family of drivers
description: Five database/sql drivers sit outside the dbimp module because of their size, and follow its conventions. They are Oracle, Cassandra, ODBC, SQLite and DuckDB.
sidebar:
  order: 11
---

dbimp holds drivers for databases that take queries over HTTP. Five more drivers follow the same conventions and live in modules of their own. They are too large or too different to share one module. Each has its own releases.

| Module | Database | Version on this site |
| --- | --- | --- |
| [github.com/xo/oracle](/sisters/oracle/) | Oracle Database | v0.4.4 |
| [github.com/xo/cassandra](/sisters/cassandra/) | Apache Cassandra and ScyllaDB | v0.3.0 |
| [github.com/xo/odbc](/sisters/odbc/) | Any database with an ODBC driver | v0.4.2 |
| [github.com/xo/sqlite3wasm](/sisters/sqlite3wasm/) | SQLite | v0.1.1 |
| [github.com/xo/duckdbwasm](/sisters/duckdbwasm/) | DuckDB | v0.1.0 |

## What they share

- The DSN is a URL, with the scheme or the name of the driver, as [the DSN](/concepts/dsn/) says.
- Options apply to one statement, as [options](/concepts/options/) says.
- Errors can print in the psql layout, as [errors](/concepts/errors/) says.
- Rows stream, and a value has the Go type that fits its database type.

## What differs

Oracle and Cassandra do not use HTTP. Oracle uses its own network protocol, and Cassandra uses the protocol of its native client, through the `gocql` package, so the module is not standard library only. ODBC needs a C driver manager on the machine, though its Go code needs no cgo. SQLite runs a WebAssembly build of SQLite on `wazero`, and has a target for `GOOS=js` that uses `syscall/js`. DuckDB does the same, with a WebAssembly build of DuckDB.

Each page says what the module documents and what it does not.

## Next

The driver pages show the install line, the DSN, a program and the types.

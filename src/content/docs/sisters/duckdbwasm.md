---
title: DuckDB Go driver (database/sql, pure Go)
description: DuckDB Go driver for database/sql with no cgo, built for the browser build of usql. Not for production use. In memory databases, DSN and a program.
---
DuckDB is an embedded analytical SQL database. The `duckdbwasm` driver is a `database/sql` driver that needs no cgo. It embeds DuckDB built for WebAssembly, and it registers the one name `duckdbwasm`. It is a sister of dbimp, in the separate module `github.com/xo/duckdbwasm`. It follows the conventions of [the dbimp family](/concepts/family/).

This driver is not meant for production use. It works, but for DuckDB in a Go program outside a web browser, use [`duckdb-go`](https://github.com/duckdb/duckdb-go) or another DuckDB driver. The main use of `duckdbwasm` is the web browser build of [usql](https://usql.app), which runs as WebAssembly.

::driver{name="duckdbwasm" part="start"}

## A working program

The program opens an in memory database, so it needs no server and no environment variable. It runs a statement and prints the rows.

::program{name="drivers/duckdbwasm"}

::driver{name="duckdbwasm" part="try"}

::driver{name="duckdbwasm" part="reference"}

## What is special about DuckDB, in pure Go

- In a program built with `GOOS=js GOARCH=wasm`, the WebAssembly engine of the browser runs DuckDB next to the Go program. On every other target, wazero runs the same module inside the Go program with its interpreter. That build is slow, and it exists so that `go test ./...` runs on any computer.
- Every database is in memory, and every connection of one `sql.DB` uses the same database. The DSN can start with the scheme `duckdbwasm:` and a name, which names nothing on disk.
- Each key of the query of the DSN is a configuration option of DuckDB, as in `duckdbwasm:tutorial?default_order=desc`.
- A query can hold more than one statement. The statements before the last one run with no arguments, and the arguments bind to the last one.
- DuckDB returns no row id for an INSERT, so `LastInsertId` returns an error. Use `RETURNING`.
- An error from DuckDB is a `*duckdbwasm.Error` with its kind. `errors.Is(err, duckdbwasm.ErrConstraint)` tests the kind.
- The module holds the extensions `core_functions`, `json` and `parquet`. It is 37 MB, and 9.1 MB with gzip.

## Related drivers

- [SQLite in pure Go](/sisters/sqlite3wasm/): the same design, for SQLite.
- [ODBC](/sisters/odbc/): reaches an external database through a driver manager.

Next: [Oracle Database](/sisters/oracle/)

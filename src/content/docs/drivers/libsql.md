---
title: libSQL and Turso Go driver (database/sql over HTTP)
description: libSQL and Turso Go driver for database/sql. Pure Go, no cgo. Talks Hrana over HTTP to sqld and Turso Cloud, with transactions. DSN, types and a program.
---
libSQL is a fork of SQLite by Turso. Its server `sqld`, and the service Turso Cloud, serve a libSQL database over the Hrana protocol on HTTP. The `libsql` driver is a pure Go `database/sql` driver for them, and it registers the one name `libsql`.

::driver{name="libsql" part="start"}

## A working program

The program reads the DSN from the environment variable `LIBSQL_DSN` and opens it with the name `libsql`. It sends a statement to the server and prints the rows.

::program{name="drivers/libsql"}

::driver{name="libsql" part="try"}

::driver{name="libsql" part="reference"}

## What is special about libSQL and Turso

- The password of the DSN is the token, as in `libsql://:token@mydb-myorg.turso.io`. The driver sends the token as a Bearer value. TLS is on unless the DSN has `tls=false`.
- A query reads its rows from `/v3/cursor`, one token at a time. `Exec` runs on `/v3/pipeline`.
- A transaction lives on a stream of Hrana, which a baton holds across requests.
- The server binds each argument as a typed value.
- A value has the Go type of the affinity of its declared type, as in the [rqlite driver](/drivers/rqlite/). A value of another storage class keeps its own Go type.
- Turso Cloud is a hosted service, so you need an account to use it. The `sqld` server runs under dbrun.

## Related drivers

- [rqlite](/drivers/rqlite/): a cluster of SQLite nodes, with no transactions.
- [SQLite in pure Go](/sisters/sqlite3wasm/): SQLite inside the program and not on a server.

Next: [Apache Phoenix and Calcite Avatica](/drivers/avatica/)

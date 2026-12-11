---
title: SQLite Go driver (database/sql, pure Go)
description: SQLite Go driver for database/sql with no cgo. SQLite is built for WebAssembly and runs in a browser or on wazero. In memory databases, DSN and a program.
---
SQLite is an embedded SQL database. The `sqlite3wasm` driver is a `database/sql` driver that needs no cgo. It embeds SQLite built for WebAssembly, and it registers the one name `sqlite3wasm`. It is a sister of dbimp, in the separate module `github.com/xo/sqlite3wasm`. It follows the conventions of [the dbimp family](/concepts/family/). It is made for Go programs that run in a web browser.

::driver{name="sqlite3wasm" part="start"}

## A working program

The program opens an in memory database, so it needs no server and no environment variable. It runs a statement and prints the rows.

::program{name="drivers/sqlite3wasm"}

::driver{name="sqlite3wasm" part="try"}

::driver{name="sqlite3wasm" part="reference"}

## What is special about SQLite, in pure Go

- In a program built with `GOOS=js GOARCH=wasm`, the WebAssembly engine of the browser runs SQLite next to the Go program, through `syscall/js`. On every other target, wazero runs the same module inside the Go program.
- The wazero build exists so that `go test ./...` runs on any computer. It is not meant for production. For SQLite in a Go program outside a browser, the README of the driver points to `mattn/go-sqlite3` and `modernc.org/sqlite`.
- Every database is in memory. The name `:memory:` opens a database for one connection. Any other name, such as `northwind.db`, opens a database that every connection of the same `sql.DB` shares.
- The DSN can start with the scheme `sqlite3wasm:`, and the key `pragma` runs a pragma on each new connection, as in `sqlite3wasm:northwind.db?pragma=foreign_keys(0)`.
- Call `Preload` before you open a named database to give it starting content, such as a file that a page fetched. `Conn.Serialize` returns the bytes of a database.
- A context with a deadline stops a long statement, in a browser too. Do not open the first connection from a function that JavaScript calls, such as an event handler. The open waits for the browser to compile the module.
- An error from SQLite is a `*sqlite3wasm.Error` with the primary and the extended result code. `errors.Is(err, sqlite3wasm.ErrConstraint)` tests the primary code.

## Related drivers

- [ODBC](/sisters/odbc/): reaches an external database through a driver manager.
- [rqlite](/drivers/rqlite/): SQLite on a server, over HTTP.
- [libSQL and Turso](/drivers/libsql/): a fork of SQLite on a server.

Next: [Oracle Database](/sisters/oracle/)

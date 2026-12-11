---
title: rqlite Go driver (database/sql over HTTP)
description: rqlite Go driver for database/sql. Pure Go, standard library only, no cgo. Sends SQLite statements to any node of an rqlite cluster over HTTP.
---
rqlite is a distributed database. Each node runs SQLite, and the nodes agree on each write through Raft. The `rqlite` driver is a pure Go `database/sql` driver that sends SQL to a node over HTTP, and it registers the one name `rqlite`.

::driver{name="rqlite" part="start"}

## A working program

The program reads the DSN from the environment variable `RQLITE_DSN` and opens it with the name `rqlite`. It sends a statement to a node and prints the rows.

::program{name="drivers/rqlite"}

::driver{name="rqlite" part="try"}

::driver{name="rqlite" part="reference"}

## What is special about rqlite

- Each call sends one statement in one request. A query goes to `/db/request`, so a write that has `RETURNING` gives its rows back. `Exec` goes to `/db/execute`.
- The server binds the arguments of the statement.
- A value has the Go type of the affinity of its declared type. A column declared `BIGINT` gives an `int64`, and a column declared `TEXT` gives a `string`. A value that SQLite stored with another storage class keeps the Go type of its JSON form.
- rqlite shares one write connection among every client, so the driver has no transactions.
- When the context has a deadline, the server stops the statement at that deadline.

## Related drivers

- [libSQL and Turso](/drivers/libsql/): another SQLite server, and it has transactions.
- [Apache Phoenix and Calcite Avatica](/drivers/avatica/): a protocol in front of other databases.

Next: [libSQL and Turso](/drivers/libsql/)

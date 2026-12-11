---
title: Apache Phoenix and Calcite Avatica Go driver (database/sql over HTTP)
description: Apache Phoenix and Calcite Avatica Go driver for database/sql. Pure Go, no cgo. Carries JDBC calls over HTTP and JSON to an Avatica server. DSN and program.
---
Avatica is a wire protocol and not a database. A client sends JDBC calls to an Avatica server over HTTP, and the server runs them on the database behind it. The `avatica` driver is a pure Go `database/sql` driver that serves the standalone Avatica server and the Apache Phoenix Query Server, over JSON. It registers the one name `avatica`.

::driver{name="avatica" part="start"}

## A working program

The program reads the DSN from the environment variable `AVATICA_DSN` and opens it with the name `avatica`. It sends a statement through the server and prints the rows.

::program{name="drivers/avatica"}

::driver{name="avatica" part="try"}

::driver{name="avatica" part="reference"}

## What is special about Apache Phoenix and Calcite Avatica

- One connection of `database/sql` is one connection of Avatica, with `autoCommit` on. Transactions are the transactions of the database behind the server.
- A query reads its rows in frames, and each next frame is fetched when it is needed. The option `WithFrameSize` sets the number of rows of a frame.
- The server binds each argument as a typed value. A value has the Go type that fits the name of its JDBC type.
- The server has no way to stop a statement, so the driver cannot stop one when the context ends.
- The two flavors are the standalone server, which dbrun starts with the release `avatica-1.29.0`, and Phoenix, which dbrun starts as `phoenix-2.0-5.0`.

## Related drivers

- [Apache Druid](/drivers/druid/): speaks SQL over its own HTTP API, and it reads only.
- [Apache Hive and Apache Impala](/drivers/hive/): also a front for engines, over HiveServer2.
- [ODBC](/sisters/odbc/): a different way to reach many databases.

Next: [Apache Druid](/drivers/druid/)

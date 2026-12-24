---
title: Exasol
description: Exasol driver for database/sql. Pure Go, no cgo. It sends JSON messages over a WebSocket, not over HTTP, with transactions and prepared statements.
---
Exasol is a database that takes its requests as JSON messages of a WebSocket. The `exasol` driver is a pure Go `database/sql` driver that speaks this API, and it registers the one name `exasol`. It does not use the HTTP request and response form that most drivers of dbimp use.

::driver{name="exasol" part="start"}

## A working program

The program reads the DSN from the environment variable `EXASOL_DSN` and opens it with the name `exasol`. It sends a SQL statement and prints the rows.

::program{name="drivers/exasol"}

::driver{name="exasol" part="try"}

::driver{name="exasol" part="reference"}

## What is special about Exasol

- Each connection is one WebSocket. The driver sends each statement as one JSON text message on it, and reads the answer as one JSON message.
- The connection uses TLS. It rejects a certificate that is not valid, unless the DSN has `validateservercertificate=false`, which a test server needs. A typical form is `exasol://sys:exasol@localhost:8563?validateservercertificate=false`.
- The DSN key `protocol` names the version of the WebSocket API that the driver asks for, from 3 to 5. The default is 3.
- The messages are compressed with zlib unless the DSN has `compression=false`.
- A query reads its rows with the command `fetch`, by the handle of the result set, about one MiB at a time.
- The server binds the arguments of a statement, which the driver prepares for it. The parameters are positional, and a named parameter is refused.
- A transaction turns autocommit off while it lasts.
- When the context ends, the driver sends `abortQuery`, reads the answer of the aborted statement, and keeps the connection.

## Related drivers

- [Google Cloud Spanner](/drivers/spanner/): a distributed SQL database over REST.
- [Databend](/drivers/databend/): a warehouse over HTTP, with transactions.
- [Oracle Database](/sisters/oracle/): a commercial SQL database, in a sister module.

Next: [Alibaba Cloud MaxCompute](/drivers/maxcompute/)

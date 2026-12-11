---
title: Trino and Presto Go driver (database/sql over HTTP)
description: Trino and Presto Go driver for database/sql. Pure Go, no cgo. One driver for both engines over HTTP, with transactions and session state. DSN and program.
---
Trino and Presto are engines that run SQL over data that other systems hold. The `trino` driver is a pure Go `database/sql` driver that serves both of them over HTTP. It registers the one name `trino`.

::driver{name="trino" part="start"}

## A working program

The program reads the DSN from the environment variable `TRINO_DSN` and opens it with the name `trino`. It sends a SQL statement and prints the rows.

::program{name="drivers/trino"}

::driver{name="trino" part="try"}

::driver{name="trino" part="reference"}

## What is special about Trino and Presto

- The driver asks `GET /v1/info` which product answered. The DSN key `flavor` skips that request.
- The path of the DSN holds a catalog and a schema, as in `trino://user@localhost:8080/memory/default`. A catalog is a connector with a name, and a schema is a group of tables in a catalog.
- A statement goes to `POST /v1/statement`, and the driver follows the `nextUri` of each page until a page has none. An error arrives in the body of a page with HTTP 200. After some rows it wraps `dbimp.ErrIncomplete`.
- The server runs a query on when its client leaves. The driver sends `DELETE` to the `nextUri` when you close the rows early and when the context ends.
- The driver sends each argument as a literal of `EXECUTE name USING`.
- A transaction starts with `START TRANSACTION` and the transaction headers. The state of a session, such as `USE` and `SET SESSION`, stays on the connection.

## Related drivers

- [Amazon Athena](/drivers/athena/): runs Trino on data in S3 as a hosted service.
- [Apache Hive and Apache Impala](/drivers/hive/): also a query engine over files.
- [Apache Drill](/drivers/drill/): queries files in place, and it reads only.

Next: [ClickHouse](/drivers/clickhouse/)

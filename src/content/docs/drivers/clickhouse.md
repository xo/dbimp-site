---
title: ClickHouse Go driver (database/sql over HTTP)
description: ClickHouse Go driver for database/sql. Pure Go, standard library only, no cgo. It queries ClickHouse over HTTP. DSN, types, options and a program that runs.
---
ClickHouse is a column store for analytics. A table has an engine, and the engine `MergeTree` keeps rows sorted by the key `ORDER BY`. The `clickhouse` driver is a pure Go `database/sql` driver that uses the HTTP interface of the server, on port 8123. It registers the one name `clickhouse`.

::driver{name="clickhouse" part="start"}

## A working program

The program reads the DSN from the environment variable `CLICKHOUSE_DSN` and opens it with the name `clickhouse`. It sends a SQL statement and prints the rows.

::program{name="drivers/clickhouse"}

::driver{name="clickhouse" part="try"}

::driver{name="clickhouse" part="reference"}

## What is special about ClickHouse

- The driver sends a statement with `POST /`. It reads the answer in the format `JSONCompactEachRowWithNamesAndTypes`, one row at a time.
- The server binds each argument as a typed parameter, such as `{p1:Int64}` with `param_p1` in the query string.
- An error after some rows comes from a marker that the server writes in the stream. It wraps `dbimp.ErrIncomplete`.
- The server runs a query on when its client leaves. The driver names each query and sends `KILL QUERY` when the context ends and when you close the rows early.
- The server has no transaction, so `BeginTx` fails with `dbimp.ErrNotSupported`.
- ClickHouse has many types. The 128 bit and 256 bit integers give a `*big.Int`, an `IPv4` or `IPv6` gives a `netip.Addr`, and a `UUID` gives a `uuid.UUID`. See [values and types](/concepts/values/).

## Related drivers

- [Databend](/drivers/databend/): a warehouse with transactions.
- [Apache Druid](/drivers/druid/): analytics that reads only.
- [Trino and Presto](/drivers/trino/): an engine over data of other systems.

Next: [Apache Drill](/drivers/drill/)

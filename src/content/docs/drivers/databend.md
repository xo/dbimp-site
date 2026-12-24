---
title: Databend
description: Databend driver for database/sql. Pure Go, standard library only, no cgo. Runs SQL over the Databend HTTP query API, with sessions and transactions.
---
Databend is a data warehouse with a dialect of SQL. The `databend` driver is a pure Go `database/sql` driver that uses the query API of Databend over HTTP. It registers the one name `databend`.

::driver{name="databend" part="start"}

## A working program

The program reads the DSN from the environment variable `DATABEND_DSN` and opens it with the name `databend`. It sends a SQL statement and prints the rows.

::program{name="drivers/databend"}

::driver{name="databend" part="try"}

::driver{name="databend" part="reference"}

## What is special about Databend

- The server binds the arguments. A positional argument fills each `?` in order, and `sql.Named("k", v)` fills `:k`.
- By default, every value arrives as text, and the driver decodes it by the type of its column. This includes an array, a map and a tuple. With the DSN key `encoding=arrow`, a result arrives in Apache Arrow, a binary format for columns.
- A result arrives one page at a time. When the context ends, or when you close the rows early, the driver kills the query on the server.
- A transaction and the effect of `SET` and `USE` live in the session of the connection.
- A DDL statement commits the transaction that is open.
- A `timestamp` is a `time.Time` in the time zone of the session. The option `WithTimezone` sets that zone.

## Related drivers

- [ClickHouse](/drivers/clickhouse/): a column store, and it has no transactions.
- [Trino and Presto](/drivers/trino/): a query engine over data that other systems hold.
- [Snowflake](/drivers/snowflake/): a hosted data warehouse.

Next: [Apache Pinot](/drivers/pinot/)

---
title: Apache Druid Go driver (database/sql over HTTP)
description: Apache Druid Go driver for database/sql. Pure Go, standard library only, no cgo. Reads data with SQL over HTTP, with typed parameters and cancel by id.
---
Apache Druid is a column store for analytics. A table is a datasource, and each row has the timestamp `__time`. The `druid` driver is a pure Go `database/sql` driver that sends SQL to the Router or the Broker over HTTP. It registers the one name `druid`.

::driver{name="druid" part="start"}

## A working program

The program reads the DSN from the environment variable `DRUID_DSN` and opens it with the name `druid`. It sends a SQL query and prints the rows.

::program{name="drivers/druid"}

::driver{name="druid" part="try"}

::driver{name="druid" part="reference"}

## What is special about Apache Druid

- The driver reads only. The SQL API of Druid refuses `INSERT`, `REPLACE`, `UPDATE` and `DELETE`, and the driver returns that refusal.
- The server binds each argument as a typed parameter.
- The driver reads each answer as `arrayLines`. An answer that ends with no empty line is cut short, and the driver returns an error for it.
- Each query has an id. The server keeps a query running when its client leaves. So when the context ends, the driver cancels the query on the server by that id.
- A `DECIMAL` column gives a `float64`, because the server computes it as a double.
- Druid has no transactions.

## Related drivers

- [Apache Pinot](/drivers/pinot/): another analytics database that reads only.
- [Apache Drill](/drivers/drill/): SQL over files, and it also reads.
- [ClickHouse](/drivers/clickhouse/): a column store that also writes.

Next: [Trino and Presto](/drivers/trino/)

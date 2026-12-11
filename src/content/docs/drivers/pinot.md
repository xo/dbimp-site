---
title: Apache Pinot Go driver (database/sql over HTTP)
description: Apache Pinot Go driver for database/sql. Pure Go, standard library only, no cgo. Runs read only SQL on a Pinot Broker over HTTP. DSN, types and a program.
---
Apache Pinot is a distributed database for analytics that takes SQL. The `pinot` driver is a pure Go `database/sql` driver that sends queries to a Pinot Broker over HTTP. It registers the one name `pinot`.

::driver{name="pinot" part="start"}

## A working program

The program reads the DSN from the environment variable `PINOT_DSN` and opens it with the name `pinot`. It sends a query to the Broker and prints the rows.

::program{name="drivers/pinot"}

::driver{name="pinot" part="try"}

::driver{name="pinot" part="reference"}

## What is special about Apache Pinot

- The driver runs queries and takes no write, because the Broker refuses every write of rows.
- A query runs on the multi-stage engine unless you choose the single-stage engine with the DSN key `engine=single` or the option `WithEngine`. The single-stage engine cuts a result that has no `LIMIT` at 10 rows.
- The server binds no argument. The driver writes each `?` into the statement as a literal of Pinot.
- Every query sends `enableNullHandling=true`, so a NULL reaches your code as `nil`.
- A broker that runs alone listens on port 8099.
- The driver stops a query on the server by the id that it gave the query, when the context ends before the answer arrives. Pinot has no transactions.

## Related drivers

- [Apache Druid](/drivers/druid/): analytics that reads only, with typed parameters.
- [ClickHouse](/drivers/clickhouse/): a column store that also writes.
- [InfluxDB](/drivers/influxdb/): time series data, with SQL or InfluxQL.

Next: [rqlite](/drivers/rqlite/)

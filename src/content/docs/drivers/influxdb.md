---
title: InfluxDB Go driver (database/sql over HTTP)
description: InfluxDB Go driver for database/sql. Pure Go, no cgo. Speaks SQL on InfluxDB 3 and InfluxQL on every release over HTTP. DSN, types, options and a program.
---
InfluxDB is a time series database, and its major versions speak different query languages. The `influxdb` driver is a pure Go `database/sql` driver that sends SQL or InfluxQL over HTTP. It registers the one name `influxdb`.

::driver{name="influxdb" part="start"}

## A working program

The program reads the DSN from the environment variable `INFLUXDB_DSN` and opens it with the name `influxdb`. It sends a query to InfluxDB and prints the rows.

::program{name="drivers/influxdb"}

::driver{name="influxdb" part="try"}

::driver{name="influxdb" part="reference"}

## What is special about InfluxDB

- The driver speaks two dialects. SQL goes to `/api/v3/query_sql`, which only InfluxDB 3 and later have. InfluxQL goes to `/query` on every release. The driver does not speak Flux.
- The DSN key `sqlmode` says which dialect a connection speaks. Its default is `prefer`, which asks the server for its release.
- The server binds the arguments in both dialects. `sql.Named("k", v)` fills `$k`, and a positional argument `n` fills `$n`.
- The SQL of InfluxDB 3 refuses `INSERT`, `UPDATE` and `DELETE`. The driver takes `INSERT` itself and writes the line protocol.
- InfluxQL gives each series of a statement a result set of its own. The first columns of a result set are `measurement`, which holds the name of the series, and its tags.
- InfluxDB has no transactions.

## Related drivers

- [Apache Druid](/drivers/druid/): analytics on time data, and it reads only.
- [Apache Pinot](/drivers/pinot/): analytics with SQL, and it reads only.
- [ClickHouse](/drivers/clickhouse/): a column store with a full SQL dialect.

Next: [ArangoDB](/drivers/arangodb/)

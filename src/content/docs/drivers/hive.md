---
title: Apache Hive and Apache Impala Go driver (database/sql over HTTP)
description: Apache Hive and Impala Go driver for database/sql. Pure Go, no cgo. Speaks HiveServer2 Thrift over HTTP, written in this module. DSN, types and a program.
---
Apache Hive is a SQL engine over Hadoop storage, and Apache Impala is a SQL engine over the same metastore. Both serve the Thrift service `TCLIService` of HiveServer2. The `hive` driver is a pure Go `database/sql` driver that speaks this service over HTTP, and it registers the one name `hive`. Impala is a flavor of it.

::driver{name="hive" part="start"}

## A working program

The program reads the DSN from the environment variable `HIVE_DSN` and opens it with the name `hive`. It sends a statement and prints the rows.

::program{name="drivers/hive"}

::driver{name="hive" part="try"}

::driver{name="hive" part="reference"}

## What is special about Apache Hive and Apache Impala

- The driver writes the binary protocol of Thrift itself, in the root package of dbimp, so it needs no Thrift package.
- A connection is one session of HiveServer2. A statement runs as an operation. The driver sends it and waits until it ends. Then it reads the rows, one page of 1000 rows at a time.
- Hive listens on port 10001 in the container of dbrun, with the path `cliservice`. Any other path fails. The DSN key `httpPath` sets the path. Impala listens on port 28000 and serves every path.
- The server binds no parameter, so the driver writes each argument into the statement as a literal.
- The driver has no transactions.
- A Hive `ARRAY`, `MAP` and `STRUCT` come from the JSON text of the server, as `[]any` and `map[string]any`.

## Related drivers

- [Trino and Presto](/drivers/trino/): one driver for two engines that speak HTTP.
- [Apache Phoenix and Calcite Avatica](/drivers/avatica/): another front for engines.
- [Alibaba Cloud MaxCompute](/drivers/maxcompute/): a hosted dialect close to Hive SQL.

Next: [Couchbase](/drivers/couchbase/)

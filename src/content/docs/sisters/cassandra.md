---
title: Apache Cassandra and ScyllaDB Go driver (database/sql)
description: Apache Cassandra and ScyllaDB Go driver for database/sql. It wraps gocql v2, and keeps the options, types and errors of dbimp. DSN, options and a program.
---
Apache Cassandra and ScyllaDB are databases with the query language CQL, which looks like SQL. The `cassandra` driver is a `database/sql` driver that wraps the Apache Cassandra Go driver, called gocql, and it registers the one name `cassandra`. It was `xo/cql` before. It is a sister of dbimp, in the separate module `github.com/xo/cassandra`, because it wraps gocql and so is not limited to the standard library. Read [the dbimp family](/concepts/family/) for the conventions that it follows.

::driver{name="cassandra" part="start"}

## A working program

The program reads the DSN from the environment variable `CASSANDRA_DSN` and opens it with the name `cassandra`. It sends a CQL statement and prints the rows.

::program{name="drivers/cassandra"}

::driver{name="cassandra" part="try"}

::driver{name="cassandra" part="reference"}

## What is special about Apache Cassandra and ScyllaDB

- The DSN is a URL with the scheme `cassandra`. The user information holds the credentials, the host part holds one host, and the path names the keyspace. Each `host` key adds one more host. An unknown key is an error that wraps `dbimp.ErrUnknownKey`.
- The key `consistency` takes `any`, `one`, `two`, `three`, `quorum`, `all`, `localQuorum`, `eachQuorum` or `localOne`. Any TLS key turns TLS on.
- All the connections of one `sql.DB` share one gocql session. The key `numConns` limits the connections to each node. To set an option that the DSN cannot express, build a `gocql.ClusterConfig` and open it with `cassandra.NewConnector`.
- CQL has no transactions, so `BeginTx` returns an error that wraps `dbimp.ErrNotSupported`. A batch is one CQL statement, so pass the whole `BEGIN BATCH ... APPLY BATCH` text to `ExecContext`.
- `ExecContext` returns no row count and no insert id. A named argument from `sql.Named` is an error, because gocql cannot bind a value by name.
- An option that Cassandra cannot honor, such as `WithReadonly` and `WithParameter`, fails the statement with an error that wraps `dbimp.ErrNotSupported`.
- A NULL scanned into a plain `*string` is an error. Scan into `sql.Null[T]` instead. Cassandra stores an empty collection as NULL, so a NULL scanned into a slice gives `nil`.

## Related drivers

- [Oracle Database](/sisters/oracle/): a SQL database, with its own wire code in Go.
- [ODBC](/sisters/odbc/): reaches many databases through a driver manager.
- [Couchbase](/drivers/couchbase/): a database that dbimp reaches over HTTP.

Next: [ODBC](/sisters/odbc/)

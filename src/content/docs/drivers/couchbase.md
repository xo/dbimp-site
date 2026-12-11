---
title: Couchbase Go driver (database/sql over HTTP)
description: Couchbase Go driver for database/sql. Pure Go, no cgo. Runs SQL++ (N1QL) on the Couchbase query service over HTTP. DSN, types, options and a program.
---
Couchbase Server is a database that has a query service, and the query service runs SQL++, which Couchbase also calls N1QL. The `couchbase` driver is a pure Go `database/sql` driver that sends SQL++ to that service over HTTP. It registers the one name `couchbase`, and it replaces the older `xo/n1ql` driver.

::driver{name="couchbase" part="start"}

## A working program

The program reads the DSN from the environment variable `COUCHBASE_DSN` and opens it with the name `couchbase`. It sends a SQL++ statement to the query service and prints the rows.

::program{name="drivers/couchbase"}

::driver{name="couchbase" part="try"}

::driver{name="couchbase" part="reference"}

## What is special about Couchbase

- The dialect is SQL++. A statement that names a collection alone needs a bucket and a scope. Set them with `WithQueryContext`, which takes a value such as `default:dbmeta._default`, or with `WithDatabase`.
- The server binds the arguments. An argument with no name fills `$1` or `?`, and `sql.Named("x", v)` fills `$x`. [Options per statement](/concepts/options/) lets you set any other parameter of the request with `WithParameter`.
- A transaction is a transaction of the query service, and `WithDurability` sets its durability. On a server with one node, such as the container of dbrun, the default durability of `majority` cannot be met and `COMMIT` fails. Use the durability `none` on such a server.
- A string that you scan into a `[]byte` is decoded from base64.
- A number is an `int64`, a `float64`, or an `*apd.Decimal` when an integer does not fit in `int64`. See [values and types](/concepts/values/) for the rest.

## Related drivers

- [SurrealDB](/drivers/surrealdb/): also a document database, and it has no transactions in this driver.
- [ArangoDB](/drivers/arangodb/): documents and graphs, with AQL in place of SQL++.
- [Azure Cosmos DB](/drivers/cosmos/): JSON documents, and the driver reads only.

Next: [SurrealDB](/drivers/surrealdb/)

---
title: SurrealDB Go driver (database/sql over HTTP)
description: SurrealDB Go driver for database/sql. Pure Go, standard library only, no cgo. Runs SurrealQL over HTTP. DSN with namespace and database, types, a program.
---
SurrealDB is a database with the query language SurrealQL. The `surrealdb` driver is a pure Go `database/sql` driver that sends SurrealQL to the server over HTTP. It registers the one name `surrealdb`.

::driver{name="surrealdb" part="start"}

## A working program

The program reads the DSN from the environment variable `SURREALDB_DSN` and opens it with the name `surrealdb`. It sends a SurrealQL statement and prints the rows.

::program{name="drivers/surrealdb"}

::driver{name="surrealdb" part="try"}

::driver{name="surrealdb" part="reference"}

## What is special about SurrealDB

- The DSN path holds the namespace and the database, as in `surrealdb://root:root@localhost:8000/test/test`. The key `auth` says where the user is defined: `root`, `namespace` or `database`.
- The driver sends each statement to `POST /rpc` in CBOR. The key `encoding=json` makes it use JSON instead, which helps when you read the traffic to debug.
- SurrealQL has named parameters only. Pass `sql.Named("x", v)` to bind `$x`.
- A query can hold several statements, and each statement is a result set. Call `Rows.NextResultSet` to move to the next one.
- The columns of a result set are the keys of its first object, in the order that the server sends them. A record id is a `RecordID`, and the other types follow [values and types](/concepts/values/).
- The driver has no transactions, because a transaction of SurrealDB lives inside one request.

## Related drivers

- [Couchbase](/drivers/couchbase/): a document database with SQL++ and real transactions.
- [ArangoDB](/drivers/arangodb/): documents and graphs, with stream transactions.
- [Neo4j](/drivers/neo4j/): a graph database with Cypher.

Next: [Neo4j](/drivers/neo4j/)

---
title: ArangoDB Go driver (database/sql over HTTP)
description: ArangoDB Go driver for database/sql. Pure Go, standard library only, no cgo. Runs AQL over the HTTP cursor API, with transactions. DSN, types and a program.
---
ArangoDB is a database for documents and graphs, and its query language is AQL. The `arangodb` driver is a pure Go `database/sql` driver that runs AQL over the cursor API of HTTP. It registers the one name `arangodb`.

::driver{name="arangodb" part="start"}

## A working program

The program reads the DSN from the environment variable `ARANGODB_DSN` and opens it with the name `arangodb`. It runs an AQL query and prints the rows.

::program{name="drivers/arangodb"}

::driver{name="arangodb" part="try"}

::driver{name="arangodb" part="reference"}

## What is special about ArangoDB

- The server binds the arguments. `sql.Named("k", v)` fills `@k`, and a positional argument `n` fills `@n`, such as `@1`. A named argument that the query uses as `@@k` names a collection.
- A query streams one batch at a time. The option `WithBatch` sets the size of a batch. The DSN key `cancel=tag` lets the driver stop a query on the server when its context ends.
- A stored document or edge is one column. For any other object, the keys of the object are the columns.
- A transaction is a stream transaction. It names every collection of the database that is not a system collection.
- AQL has no `CREATE` or `DROP`. The driver takes `CREATE` and `DROP` of collections and indexes itself.
- A statement outside a transaction that uses `WithReadonly` fails with `dbimp.ErrNotSupported`, because the cursor has no option that refuses a write.

## Related drivers

- [Neo4j](/drivers/neo4j/): a graph database with Cypher.
- [Couchbase](/drivers/couchbase/): documents with SQL++.
- [Azure Cosmos DB](/drivers/cosmos/): documents, and the driver reads only.

Next: [Databend](/drivers/databend/)

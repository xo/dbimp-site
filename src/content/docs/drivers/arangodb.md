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
- The DSN takes three keys for the check of the TLS certificate. Each needs `tls=true`, and the driver refuses a DSN that sets one without it. `tls_server_name` is the name that the certificate must hold, and the default is the host of the DSN. `tls_ca` is the PEM text of the certificate authority that signs the certificate of the server, or the path of a file that holds it. The driver trusts that authority and no other. `tls_skip_verify=true` accepts any certificate, which is a last resort, and it cannot appear with `tls_ca`. Use `tls_ca` with `tls_server_name` when you reach a server through a tunnel or a port forward, because the certificate names the service and not `127.0.0.1`.

## Related drivers

- [Neo4j](/drivers/neo4j/): a graph database with Cypher.
- [Couchbase](/drivers/couchbase/): documents with SQL++.
- [Azure Cosmos DB](/drivers/cosmos/): documents, and the driver reads only.

Next: [Databend](/drivers/databend/)

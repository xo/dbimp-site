---
title: Google Cloud Spanner Go driver (database/sql over HTTP)
description: Google Cloud Spanner Go driver for database/sql. Pure Go, standard library only, no cgo. Runs GoogleSQL over the REST API, never gRPC, with transactions.
---
Google Cloud Spanner is a hosted, distributed SQL database. The `spanner` driver is a pure Go `database/sql` driver that runs GoogleSQL over its REST API with HTTPS and JSON, and never over gRPC. It registers the one name `spanner`.

::driver{name="spanner" part="start"}

## A working program

The program reads the DSN from the environment variable `SPANNER_DSN` and opens it with the name `spanner`. It sends a GoogleSQL statement and prints the rows.

::program{name="drivers/spanner"}

::driver{name="spanner" part="try"}

::driver{name="spanner" part="reference"}

## What is special about Google Cloud Spanner

- The path of the DSN holds the project, the instance and the database. The key `credential_file` names the key file of a service account. The driver signs a token request with its private key and renews the token before it ends.
- A DSN for the emulator, such as `spanner://localhost:9020/p/i/d`, needs no credential. Use the emulator release `spanneremulator-1.5.59` of dbrun. The other release of dbrun is Spanner Omni, which serves gRPC only, so this driver cannot use it.
- `BeginTx` calls `beginTransaction`. A DML statement outside a transaction runs in a transaction that the driver begins and commits.
- A transaction that the server aborts returns `ErrAborted`. You must run the whole transaction again.
- A DDL statement goes to `updateDatabaseDdl`, and the driver waits until its operation is done.
- Spanner binds named parameters as `@name`. The driver turns each `?` into a name for you.

## Related drivers

- [Google BigQuery](/drivers/bigquery/): also GoogleSQL, with no transactions.
- [Azure Cosmos DB](/drivers/cosmos/): another hosted database, and it reads only.
- [Exasol](/drivers/exasol/): SQL with transactions, over a WebSocket.

Next: [Exasol](/drivers/exasol/)

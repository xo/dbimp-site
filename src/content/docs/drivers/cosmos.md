---
title: Azure Cosmos DB Go driver (database/sql over HTTP)
description: Azure Cosmos DB Go driver for database/sql. Pure Go, standard library only, no cgo. Reads documents of the API for NoSQL with SQL over HTTPS. DSN and options.
---
Azure Cosmos DB with the API for NoSQL is a document database that takes a query as SQL. The `cosmos` driver is a pure Go `database/sql` driver that sends a query to the documents of one container over HTTPS. It registers the one name `cosmos`.

::driver{name="cosmos" part="start"}

## A working program

The program reads the DSN from the environment variable `COSMOS_DSN` and opens it with the name `cosmos`. The DSN names a database and a container, and the driver cannot make them. So the program first makes them with the REST API of Cosmos DB, if they do not exist. It signs those two requests with the master key of the DSN, and it writes the signature with the standard library. Then it sends a query to the container and prints the rows. When it ends, it deletes the database or the container that it made, and it leaves one that it found.

::program{name="drivers/cosmos"}

::driver{name="cosmos" part="try"}

::driver{name="cosmos" part="reference"}

## What is special about Azure Cosmos DB

- The DSN is `cosmos://x:<key>@host/<database>/<container>`. The user is `x`, and the password is the master key of the account, which signs each request.
- The driver reads only. The SQL of Cosmos DB has no statement that writes, so `Exec` fails with `dbimp.ErrNotSupported`.
- The columns of a result are the keys of its first row, in the order that they arrive. A later row that lacks a key has `nil` for it, and a later row with a new key is an error. A result whose rows are not objects, such as the rows of `SELECT VALUE`, has one column, named `$1`.
- The driver sends a query as it is and does not plan it across partitions. The hosted service answers an aggregate, `TOP`, `ORDER BY`, `OFFSET LIMIT`, `DISTINCT` or `GROUP BY` across partitions with an error. Name the partition key with `WithPartitionKey` or the DSN key `partitionkey`.
- The emulator speaks HTTPS with a certificate that no authority signed. The URL that dbrun prints holds the key `InsecureSkipVerify=true` for it.

## Related drivers

- [Amazon DynamoDB](/drivers/dynamodb/): a cloud store of items, with PartiQL.
- [Couchbase](/drivers/couchbase/): documents with SQL++ and transactions.
- [Elasticsearch](/drivers/elasticsearch/): documents with SQL, and it reads only.

Next: [Google Cloud Spanner](/drivers/spanner/)

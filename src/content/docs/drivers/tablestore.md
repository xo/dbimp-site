---
title: Alibaba Cloud Tablestore Go driver (database/sql over HTTP)
description: Alibaba Cloud Tablestore Go driver for database/sql. Pure Go, no cgo. Runs SQL over HTTPS with protobuf and FlatBuffers written in this module.
---
Tablestore is a hosted wide column store of Alibaba Cloud that has a SQL query API. The `tablestore` driver is a pure Go `database/sql` driver that calls this API over HTTPS. It registers the one name `tablestore`.

::driver{name="tablestore" part="start"}

## A working program

The program reads the DSN from the environment variable `TABLESTORE_DSN` and opens it with the name `tablestore`. It sends a SQL statement to your instance and prints the rows.

::program{name="drivers/tablestore"}

::driver{name="tablestore" part="try"}

::driver{name="tablestore" part="reference"}

## What is special about Alibaba Cloud Tablestore

- Tablestore is a hosted service and dbrun has no server for it. You need an access key id, its secret, and an instance. The DSN holds them as the user, the password and the path.
- A request and an answer are protobuf, and the rows of an answer are FlatBuffers. The driver writes both encodings with the standard library.
- SQL works over a mapping table, which names a table of Tablestore. The server runs `SELECT`, `INSERT`, `UPDATE` and `DELETE`, and it refuses a second statement in the same call.
- The server binds no parameter, so the driver writes each argument into the statement as a literal.
- The columns of a result come with their types, and the driver reads each value by the type of its column.
- The driver signs each request, and it reads no credential from the environment or from a file. Tablestore has no transaction in SQL, so `BeginTx` fails with `dbimp.ErrNotSupported`.

## Related drivers

- [Alibaba Cloud MaxCompute](/drivers/maxcompute/): a hosted warehouse of the same company.
- [Amazon DynamoDB](/drivers/dynamodb/): a store of items with PartiQL.
- [Azure Cosmos DB](/drivers/cosmos/): another hosted store, and it reads only.

Next: [Apache Hive and Apache Impala](/drivers/hive/)

---
title: Amazon DynamoDB Go driver (database/sql over HTTP)
description: Amazon DynamoDB Go driver for database/sql. Pure Go, standard library only, no cgo. Runs PartiQL through ExecuteStatement over HTTP. DSN, types, options.
---
Amazon DynamoDB is a store of items. An item is a map of attributes, and each table has a key of one or two attributes. The `dynamodb` driver is a pure Go `database/sql` driver that runs PartiQL, a dialect like SQL, over HTTP. It registers the one name `dynamodb`.

::driver{name="dynamodb" part="start"}

## A working program

The program reads the DSN from the environment variable `DYNAMODB_DSN` and opens it with the name `dynamodb`. A PartiQL statement cannot make a table, and the driver sends no DDL. So the program first makes a table with the `CreateTable` call of the API, which it signs with `dbimp.SignV4`, the AWS Signature Version 4 code that the root package exports. It waits until the table is active, puts two items in it with PartiQL, prints the rows of `SELECT *`, and deletes the table when it ends. If the table exists already, the program stops and leaves it alone.

::program{name="drivers/dynamodb"}

::driver{name="dynamodb" part="try"}

::driver{name="dynamodb" part="reference"}

## What is special about Amazon DynamoDB

- The DSN holds the key and the secret of AWS, and the region is the key `region`. The driver signs each request with AWS Signature Version 4, which it writes with the standard library.
- A statement is PartiQL, which the driver sends with `ExecuteStatement`. The server binds each `?` as a typed value. The driver refuses a count of arguments that is not the count of placeholders, because the server accepts too many with no error.
- `SELECT *` gives one column, which holds each item as a `map[string]any`. A missing attribute and `NULL` are one value, `nil`.
- The driver follows `NextToken` to the end of a result, one page at a time.
- The driver sends no DDL. You make a table through the API of DynamoDB.
- DynamoDB has no transaction that `database/sql` can express, so `BeginTx` fails with `dbimp.ErrNotSupported`.
- The driver is tested against DynamoDB Local, which dbrun starts. The cloud service needs an AWS account.

## Related drivers

- [Azure Cosmos DB](/drivers/cosmos/): another cloud store of documents, and it reads only.
- [Amazon Athena](/drivers/athena/): an AWS service that runs SQL over S3.
- [Elasticsearch](/drivers/elasticsearch/): a document store with SQL.

Next: [Snowflake](/drivers/snowflake/)

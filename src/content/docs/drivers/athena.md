---
title: Amazon Athena Go driver (database/sql over HTTP)
description: Amazon Athena Go driver for database/sql. Pure Go, standard library only, no cgo. Runs SQL on data in S3 through the Athena JSON API, signed with AWS SigV4.
---
Amazon Athena is a service that runs SQL over data in Amazon S3 and in the AWS Glue Data Catalog. The `athena` driver is a pure Go `database/sql` driver that uses its JSON API with HTTPS. It registers the one name `athena`.

::driver{name="athena" part="start"}

## A working program

The program reads the DSN from the environment variable `ATHENA_DSN` and opens it with the name `athena`. It sends a SQL statement to your account and prints the rows.

::program{name="drivers/athena"}

::driver{name="athena" part="try"}

::driver{name="athena" part="reference"}

## What is special about Amazon Athena

- Athena is a hosted service with no emulator, and dbrun has no server for it. You need an AWS account and a workgroup. The results go to an S3 location. Set it with the DSN key `output` or the option `WithOutput`, unless the workgroup sets one.
- The region comes from the host of the DSN. The driver signs each request with AWS Signature Version 4, and it reads no credential from the environment or from a file.
- A statement is three or more calls: `StartQueryExecution`, `GetQueryExecution` until the query ends, and `GetQueryResults`. When the context ends while the query runs, the driver sends `StopQueryExecution`.
- The server binds each `?` with `ExecutionParameters`, and the driver writes each argument as a SQL literal.
- Every value arrives as text, and the driver decodes it by the type of the column. The text of an `ARRAY`, a `MAP` and a `ROW` has no escape, so the driver returns it as a `string`.
- Athena has no transactions, so `BeginTx` fails with `dbimp.ErrNotSupported`.

## Related drivers

- [Trino and Presto](/drivers/trino/): the same engine family, on a server that you run.
- [Google BigQuery](/drivers/bigquery/): a hosted warehouse with a key file.
- [Amazon DynamoDB](/drivers/dynamodb/): another AWS service, signed the same way.

Next: [Azure Cosmos DB](/drivers/cosmos/)

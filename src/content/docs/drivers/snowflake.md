---
title: Snowflake Go driver (database/sql over HTTP)
description: Snowflake Go driver for database/sql. Pure Go, standard library only, no cgo. Runs SQL over the Snowflake SQL REST API with a signed JWT. DSN and program.
---
Snowflake is a hosted data warehouse. The `snowflake` driver is a pure Go `database/sql` driver that uses its SQL REST API, `/api/v2/statements`, with HTTPS and JSON. It registers the one name `snowflake`.

::driver{name="snowflake" part="start"}

## A working program

The program reads the DSN from the environment variable `SNOWFLAKE_DSN` and opens it with the name `snowflake`. It sends a SQL statement to your account and prints the rows.

::program{name="drivers/snowflake"}

::driver{name="snowflake" part="try"}

::driver{name="snowflake" part="reference"}

## What is special about Snowflake

- Snowflake is a hosted service and dbrun has no server for it. You need your own account and a key pair for a user.
- The password of the DSN is the private key of the user, as the base64url text of its PKCS8 DER bytes. The driver signs a token with RS256 and signs a new one before the old one ends. It sends the token, and never the key, and only to the host of the DSN.
- The driver starts each statement with `async=true` and polls its handle. This lets it cancel the statement when the context ends or when you close the rows early.
- The server runs the whole statement before it sends the first partition, so an error comes before any row. The driver reads each later partition with `GET`, in order and one at a time.
- The server has no session across two requests, so the driver has no transactions.

## Related drivers

- [Databricks](/drivers/databricks/): a hosted lakehouse with a token.
- [Google BigQuery](/drivers/bigquery/): a hosted warehouse with a key file.
- [Amazon Athena](/drivers/athena/): a hosted engine over S3.

Next: [Databricks](/drivers/databricks/)

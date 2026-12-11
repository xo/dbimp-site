---
title: Databricks Go driver (database/sql over HTTP)
description: Databricks Go driver for database/sql. Pure Go, standard library only, no cgo. Runs SQL on a warehouse through the Statement Execution API over HTTPS.
---
Databricks is a hosted lakehouse, and a SQL warehouse of it answers SQL. The `databricks` driver is a pure Go `database/sql` driver that uses its SQL Statement Execution API, `/api/2.0/sql/statements`, with HTTPS and JSON. It registers the one name `databricks`.

::driver{name="databricks" part="start"}

## A working program

The program reads the DSN from the environment variable `DATABRICKS_DSN` and opens it with the name `databricks`. It sends a SQL statement to your warehouse and prints the rows.

::program{name="drivers/databricks"}

::driver{name="databricks" part="try"}

::driver{name="databricks" part="reference"}

## What is special about Databricks

- Databricks is a hosted service and dbrun has no server for it. You need a workspace and a SQL warehouse.
- The password of the DSN is a personal access token of a user or of a service principal. The user name is `token`. The driver sends it as a Bearer value, and only to the host of the DSN. The path of the DSN is the id of the warehouse.
- The DSN keys `catalog` and `schema` choose where a statement runs.
- The driver asks for the result in the format `JSON_ARRAY` with the disposition `INLINE`. It sends each statement with a wait of 50 seconds and polls a statement that still runs.
- The server has no session across two requests. The driver has no transactions, and a `SET`, a `USE`, a temporary view or a variable does not reach the next statement.

## Related drivers

- [Snowflake](/drivers/snowflake/): a hosted warehouse, with a key pair in place of a token.
- [Amazon Athena](/drivers/athena/): SQL over S3.
- [Google BigQuery](/drivers/bigquery/): a hosted warehouse with an emulator under dbrun.

Next: [Google BigQuery](/drivers/bigquery/)

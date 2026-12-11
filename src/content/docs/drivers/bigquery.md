---
title: Google BigQuery Go driver (database/sql over HTTP)
description: Google BigQuery Go driver for database/sql. Pure Go, standard library only, no cgo. Runs GoogleSQL over the BigQuery REST API with a service account key.
---
Google BigQuery is a hosted data warehouse. The `bigquery` driver is a pure Go `database/sql` driver that runs GoogleSQL through its REST API, `POST /bigquery/v2/projects/{project}/queries`, with HTTPS and JSON. It registers the one name `bigquery`.

::driver{name="bigquery" part="start"}

## A working program

The program reads the DSN from the environment variable `BIGQUERY_DSN` and opens it with the name `bigquery`. It sends a GoogleSQL statement and prints the rows.

::program{name="drivers/bigquery"}

::driver{name="bigquery" part="try"}

::driver{name="bigquery" part="reference"}

## What is special about Google BigQuery

- The host of the DSN is the project, and the path is the dataset of each statement, with an optional location before it. A secret is never in the URL. The key `credential_file` names the key file of a service account, and the driver signs a token request with it.
- The hosted service needs a Google Cloud project, a service account with a key, and a dataset. dbrun starts an emulator, a community project that Google does not maintain. It answers some requests in another way than the service. For the emulator, the DSN names its address in the key `endpoint` and sets `disable_auth=true`.
- The driver sends `useLegacySql` as false. If a query still runs after a short wait, the driver polls the job with `jobs.getQueryResults`. It cancels the job with `jobs.cancel` when the context ends.
- The server binds each argument with an explicit type.
- The driver has no transactions, because a transaction needs a session across requests.

## Related drivers

- [Google Cloud Spanner](/drivers/spanner/): also GoogleSQL, with transactions.
- [Snowflake](/drivers/snowflake/): a hosted warehouse with a private key.
- [Amazon Athena](/drivers/athena/): a hosted engine over S3.

Next: [Amazon Athena](/drivers/athena/)

---
title: OpenSearch Go driver (database/sql over HTTP)
description: OpenSearch Go driver for database/sql. Pure Go, standard library only, no cgo. Runs read only SQL through the SQL plugin over HTTP. DSN, types, options.
---
OpenSearch is a search engine with a document store. A query reaches it in the Query DSL, in PPL, or in SQL through the SQL plugin at `POST /_plugins/_sql`. The `opensearch` driver is a pure Go `database/sql` driver that sends SQL only, and it registers the one name `opensearch`.

::driver{name="opensearch" part="start"}

## A working program

The program reads the DSN from the environment variable `OPENSEARCH_DSN` and opens it with the name `opensearch`. It sends a SQL query and prints the rows.

::program{name="drivers/opensearch"}

::driver{name="opensearch" part="try"}

::driver{name="opensearch" part="reference"}

## What is special about OpenSearch

- The driver reads only. SQL in OpenSearch takes `SELECT`, `SHOW` and `DESCRIBE`, and the driver returns the refusal of the server for a write. A write goes through the document API, which the driver does not speak.
- The server keeps no argument apart from the text of the statement. So the driver writes each argument into the statement as a literal.
- The driver sends a page size with each plain `SELECT` and follows the cursor to the last page. A cursor serves once, so the driver never reads a page twice.
- The SQL plugin has no way to stop a statement. A cancelled context closes the request and the cursor only.
- The server applies caps to a result and gives no sign. The OpenSearch document of dbimp lists them.
- OpenSearch has no transactions.

## Related drivers

- [Elasticsearch](/drivers/elasticsearch/): the engine that OpenSearch forked from, with a different SQL API.
- [Apache Solr](/drivers/solr/): a search server with Parallel SQL.

Next: [Amazon DynamoDB](/drivers/dynamodb/)

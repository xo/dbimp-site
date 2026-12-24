---
title: OpenSearch
description: OpenSearch driver for database/sql. Pure Go, standard library only, no cgo. Reads with SQL over HTTP, and writes one document at a time. DSN, types, options.
---
OpenSearch is a search engine with a document store. A query reaches it in the Query DSL, in PPL, or in SQL through the SQL plugin at `POST /_plugins/_sql`. The `opensearch` driver is a pure Go `database/sql` driver that reads with SQL and writes through the document API. It registers the one name `opensearch`.

::driver{name="opensearch" part="start"}

## A working program

The program reads the DSN from the environment variable `OPENSEARCH_DSN` and opens it with the name `opensearch`. It sends a SQL query and prints the rows.

::program{name="drivers/opensearch"}

::driver{name="opensearch" part="try"}

::driver{name="opensearch" part="reference"}

## What is special about OpenSearch

- SQL in OpenSearch takes `SELECT`, `SHOW` and `DESCRIBE`, and the server refuses every write. So `Exec` reads `INSERT`, `UPDATE` and `DELETE` itself, and sends each document to the document API. The table is the index, and the column `_id` is the id of the document. The `WHERE` of an `UPDATE` and of a `DELETE` must be `_id = value`, so each of the two changes one document at most.
- An `INSERT` fails if the id exists or if the index does not exist. An `UPDATE` merges an object into the field, and it cannot remove a field. `WithReadonly(true)` refuses a write.
- The server keeps no argument apart from the text of the statement. So the driver writes each argument of a `SELECT` into the statement as a literal.
- The driver sends a page size with each plain `SELECT` and follows the cursor to the last page. A cursor serves once, so the driver never reads a page twice.
- The SQL plugin has no way to stop a statement. A cancelled context closes the request and the cursor only.
- The server applies caps to a result and gives no sign. The OpenSearch document of dbimp lists them.
- OpenSearch has no transactions.
- The DSN takes three keys for the check of the TLS certificate. Each needs `tls=true`, and the driver refuses a DSN that sets one without it. `tls_server_name` is the name that the certificate must hold, and the default is the host of the DSN. `tls_ca` is the PEM text of the certificate authority that signs the certificate of the server, or the path of a file that holds it. The driver trusts that authority and no other. `tls_skip_verify=true` accepts any certificate, which is a last resort, and it cannot appear with `tls_ca`. Use `tls_ca` with `tls_server_name` when you reach a server through a tunnel or a port forward, because the certificate names the service and not `127.0.0.1`.

## Related drivers

- [Elasticsearch](/drivers/elasticsearch/): the engine that OpenSearch forked from, with a different SQL API.
- [Apache Solr](/drivers/solr/): a search server with Parallel SQL.

Next: [Amazon DynamoDB](/drivers/dynamodb/)

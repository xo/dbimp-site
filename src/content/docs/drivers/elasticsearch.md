---
title: Elasticsearch Go driver (database/sql over HTTP)
description: Elasticsearch Go driver for database/sql. Pure Go, standard library only, no cgo. Runs read only SQL through POST /_sql over HTTP. DSN, types, options.
---
Elasticsearch is a search engine with a document store. A query reaches it in the Query DSL, in ES|QL, or in SQL through `POST /_sql`. The `elasticsearch` driver is a pure Go `database/sql` driver that sends SQL only, and it registers the one name `elasticsearch`.

::driver{name="elasticsearch" part="start"}

## A working program

The program reads the DSN from the environment variable `ELASTICSEARCH_DSN` and opens it with the name `elasticsearch`. It sends a SQL query and prints the rows.

::program{name="drivers/elasticsearch"}

::driver{name="elasticsearch" part="try"}

::driver{name="elasticsearch" part="reference"}

## What is special about Elasticsearch

- The driver reads only. SQL in Elasticsearch takes `SELECT`, `SHOW`, `DESCRIBE` and `SYS`, and the server refuses every write with a parse error that the driver returns. A write goes through the document API, which the driver does not speak.
- The server binds each argument from the array `params`.
- The driver follows the cursor to the last page, and it closes the cursor of a result that you leave before the end. A failure on a later page wraps `dbimp.ErrIncomplete`.
- The server cancels a statement when the client leaves, so a cancelled context only closes the request.
- An `ip` column and a `version` column give a `string`, because SQL names both `VARCHAR`.
- Elasticsearch has no transactions.
- The DSN takes three keys for the check of the TLS certificate. Each needs `tls=true`, and the driver refuses a DSN that sets one without it. `tls_server_name` is the name that the certificate must hold, and the default is the host of the DSN. `tls_ca` is the PEM text of the certificate authority that signs the certificate of the server, or the path of a file that holds it. The driver trusts that authority and no other. `tls_skip_verify=true` accepts any certificate, which is a last resort, and it cannot appear with `tls_ca`. Use `tls_ca` with `tls_server_name` when you reach a server through a tunnel or a port forward, because the certificate names the service and not `127.0.0.1`.

## Related drivers

- [OpenSearch](/drivers/opensearch/): the same idea with a different SQL plugin.
- [Apache Solr](/drivers/solr/): a search server with Parallel SQL.
- [Amazon DynamoDB](/drivers/dynamodb/): a key store with a SQL like language.

Next: [OpenSearch](/drivers/opensearch/)

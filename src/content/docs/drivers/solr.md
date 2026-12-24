---
title: Apache Solr
description: Apache Solr driver for database/sql. Pure Go, standard library only, no cgo. Reads a collection with Parallel SQL over HTTP, and writes one document at a time.
---
Apache Solr is a search server built on Apache Lucene. A collection holds documents, and Parallel SQL reads a collection as a table. The `solr` driver is a pure Go `database/sql` driver that sends SQL to a collection over HTTP. It registers the one name `solr`.

::driver{name="solr" part="start"}

## A working program

The program reads the DSN from the environment variable `SOLR_DSN` and opens it with the name `solr`. It sends a SQL query to a collection and prints the rows.

::program{name="drivers/solr"}

::driver{name="solr" part="try"}

::driver{name="solr" part="reference"}

## What is special about Apache Solr

- The DSN path names the collection, as in `solr://admin:pass@localhost:8983/books`. A `SELECT` is `POST /solr/<collection>/sql`.
- The SQL of Solr refuses `INSERT`, `UPDATE` and `DELETE`. So `Exec` reads the three statements itself, and sends each document to the update handler of the collection that the table names. The `WHERE` of an `UPDATE` and of a `DELETE` must be `key = value`, so each of the two changes one document at most. The key is the unique key of the schema.
- An `INSERT` fails if the id exists. The driver refuses an `UPDATE` on a collection that has a field that the update would lose. `WithReadonly(true)` refuses a write.
- The server binds no argument, so the driver writes each argument of a `SELECT` into the statement as a literal.
- The answer names no type. The driver reads the type of each column from `metadata.COLUMNS` and from the luke handler. It does this once for each table and connection, and it decodes each value by that type.
- Solr has no transactions, and it has no way to stop a statement of `/sql`.
- The DSN takes three keys for the check of the TLS certificate. Each needs `tls=true`, and the driver refuses a DSN that sets one without it. `tls_server_name` is the name that the certificate must hold, and the default is the host of the DSN. `tls_ca` is the PEM text of the certificate authority that signs the certificate of the server, or the path of a file that holds it. The driver trusts that authority and no other. `tls_skip_verify=true` accepts any certificate, which is a last resort, and it cannot appear with `tls_ca`. Use `tls_ca` with `tls_server_name` when you reach a server through a tunnel or a port forward, because the certificate names the service and not `127.0.0.1`.

## Related drivers

- [Elasticsearch](/drivers/elasticsearch/): a search engine with SQL.
- [OpenSearch](/drivers/opensearch/): a search engine with a SQL plugin.
- [Apache Drill](/drivers/drill/): SQL over files.

Next: [Elasticsearch](/drivers/elasticsearch/)

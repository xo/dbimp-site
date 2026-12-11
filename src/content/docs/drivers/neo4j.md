---
title: Neo4j Go driver (database/sql over HTTP)
description: Neo4j Go driver for database/sql. Pure Go, no cgo. Runs Cypher over the HTTP Query API, not Bolt. DSN, types, options, transactions and a program.
---
Neo4j is a graph database, and its query language is Cypher. The `neo4j` driver is a pure Go `database/sql` driver that sends Cypher to the Query API of Neo4j over HTTP. It registers the one name `neo4j`.

::driver{name="neo4j" part="start"}

## A working program

The program reads the DSN from the environment variable `NEO4J_DSN` and opens it with the name `neo4j`. It sends a Cypher statement and prints the rows.

::program{name="drivers/neo4j"}

::driver{name="neo4j" part="try"}

::driver{name="neo4j" part="reference"}

## What is special about Neo4j

- The driver speaks HTTP to port 7474, or HTTPS to port 7473 when the DSN has `tls=true`. It does not speak Bolt. A URL that the tools of Neo4j write, such as `neo4j://host:7687`, names the port of Bolt, so change the port.
- The server binds the arguments. `sql.Named("k", v)` fills `$k`, and a positional argument `n` fills `$n`, such as `$1`.
- Each value keeps its type in typed JSON. The temporal types of Neo4j become `dbimp.Date`, `dbimp.LocalTime` and similar types, as [values and types](/concepts/values/) explains.
- A transaction is an explicit transaction of the Query API.
- The server does not stop a query when the client disconnects. The DSN key `cancel`, and the option `WithCancel`, say how the driver stops a query when its context ends. See [context and cancellation](/concepts/context/).

## Related drivers

- [ArangoDB](/drivers/arangodb/): another database for graphs, with AQL.
- [SurrealDB](/drivers/surrealdb/): records and graphs, with no transactions in this driver.
- [Couchbase](/drivers/couchbase/): documents, with SQL++.

Next: [InfluxDB](/drivers/influxdb/)

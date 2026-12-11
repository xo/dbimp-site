---
title: Apache Drill Go driver (database/sql over HTTP)
description: Apache Drill Go driver for database/sql. Pure Go, standard library only, no cgo. Reads files and stores in place with SQL over the Drill REST interface.
---
Apache Drill is a SQL engine that queries files and other stores in place, with no schema that a person declares first. The `drill` driver is a pure Go `database/sql` driver that sends SQL to the REST interface of Drill, on port 8047. It registers the one name `drill`.

::driver{name="drill" part="start"}

## A working program

The program reads the DSN from the environment variable `DRILL_DSN` and opens it with the name `drill`. It sends a SQL query and prints the rows.

::program{name="drivers/drill"}

::driver{name="drill" part="try"}

::driver{name="drill" part="reference"}

## What is special about Apache Drill

- The driver reads. The server runs `CREATE TABLE AS` and refuses `INSERT`, `UPDATE` and `DELETE`, and the driver returns that refusal.
- The server binds no argument, so the driver writes each argument into the statement as a literal.
- A query that fails after some rows ends with the state `FAILED` and no message. The driver reads the message from the profile of the query.
- The driver cancels a query by its `queryId` when the context ends, because the server runs a query on when its client leaves.
- A column whose type changes between two files gives NULL for each value of the second type, and the answer gives no sign. Write `typeof(column)` in the statement to find such a value.
- Drill has no transactions.

## Related drivers

- [Apache Druid](/drivers/druid/): analytics data, and it reads only.
- [Apache Solr](/drivers/solr/): SQL on a search collection.
- [Trino and Presto](/drivers/trino/): another engine over data that other systems hold.

Next: [Apache Solr](/drivers/solr/)

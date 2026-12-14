---
title: Cassandra paging with database/sql
description: The cassandra sister driver reads a thousand rows page by page through database/sql and keeps NULL as nil. Program and measured output.
---

The program inserts a thousand rows, reads them with a page size of one hundred and sums a column. Half of the rows have a NULL note. The driver is the [cassandra sister driver](/sisters/cassandra/).

::program{name="showcase/cassandra"}

::cast[Cassandra paging with database/sql]{name="cassandra"}

## What the output says

The line says the page size, the number of rows, the sum and the number of NULL notes. The sum of one to one thousand is 500500, and five hundred notes are NULL, so the rows arrived whole.

The recording ran against `cassandra-5.0` from dbrun, and the output above is from that run.

## Next

[ODBC](/showcase/odbc/) maps the types of PostgreSQL through an ODBC driver.

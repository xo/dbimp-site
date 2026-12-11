---
title: Showcase of dbimp drivers
description: Real runs of dbimp drivers, recorded in a terminal. They show bounded memory, a cancelled query, errors, types, transactions and one program on three databases.
sidebar:
  order: 0
---

Each page shows a program, a recording of its real run against a test server, and the text of the output beside it. A server started by [dbrun](/concepts/dbrun/) answered every run. Nothing in the output is invented.

## On ClickHouse

- [Streaming](/showcase/streaming/): five million rows with bounded memory.
- [A cancelled query](/showcase/cancel/): a deadline stops a long query, and the connection stays usable.
- [A verbose error](/showcase/verbose-error/): the psql layout and a refused login.
- [Types](/showcase/types/): decimals, dates, NULL and arrays.
- [A round trip](/showcase/roundtrip/): values written through placeholders and read back.

## On other databases

- [A transaction](/showcase/transaction/): a rollback and a commit on libSQL.
- [One program, three databases](/showcase/portable/): only the DSN changes.
- [SQLite with no server](/showcase/sqlite/): the sister driver, with no cgo.
- [Oracle](/showcase/oracle/): vectors, booleans, intervals and a verbose error.
- [Cassandra](/showcase/cassandra/): paging over a thousand rows.
- [ODBC](/showcase/odbc/): the types of a PostgreSQL ODBC driver, mapped to Go.

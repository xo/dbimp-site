---
title: Streaming rows and column types
description: A dbimp driver decodes a result one row at a time, so memory stays bounded. Rows keep the column order of the statement and report their database types.
sidebar:
  order: 5
---

A dbimp driver reads the body of an answer with a streaming decoder. It never holds a whole result. A query that returns five million rows uses a few megabytes, as the [streaming showcase](/showcase/streaming/) measures.

## Rules for rows

1. A row keeps the column order of the statement. The driver never sorts the columns.
2. Each value is a decoded Go value. The driver never returns JSON text in place of a value.
3. A NULL reaches `database/sql` as `nil`.

`SurrealDB` is the one place where the order comes from the server. The server sorts the keys of an object, and the driver cannot change that.

## Column types

`sql.ColumnType` tells you the database type name, the Go scan type and whether the column can be NULL. The program prints them for four columns, and scans the nullable columns into `sql.Null` types.

::program{name="concepts/rows"}

## Next

[Values and types](/concepts/values/) lists the Go type that each kind of database type becomes.

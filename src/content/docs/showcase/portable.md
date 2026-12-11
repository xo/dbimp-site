---
title: One Go program on three databases
description: The same database/sql program runs on ClickHouse, rqlite and libSQL through dbimp drivers. Only the driver name and the DSN change. Program and recording.
---

The program takes the driver name and the DSN as arguments. It imports three drivers and runs one query on whichever you name. The query is `SELECT 1 + 1 AS two, 'text' AS s`, which all three accept.

::program{name="showcase/portable"}

::cast[The same program on three databases]{name="portable"}

## What the output says

Each block starts with the command. The three databases give the same two columns, in the same order. The Go types can differ where the databases differ, so the program prints them.

This works because every driver follows [the same conventions](/concepts/dsn/) for the DSN and the rows.

## Next

[SQLite with no server](/showcase/sqlite/) needs no container at all.

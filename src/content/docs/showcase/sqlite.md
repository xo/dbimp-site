---
title: SQLite in pure Go with database/sql
description: The sqlite3wasm sister driver runs SQLite in memory through database/sql with no cgo and no server. Program and recording of a million-row read.
---

The program uses `sqlite3wasm`, one of the [sister drivers](/concepts/family/). It needs no server. It creates a table in memory, inserts rows, shows a NULL and reads a million rows.

::program{name="showcase/sqlite"}

::cast[SQLite with no server and no cgo]{name="sqlite"}

## What the output says

The first two blocks are rows with their Go types. The second row has a NULL note, which is `nil`. The last line reads a million rows from the database and prints their count and sum.

The [driver page](/sisters/sqlite3wasm/) has the install line and the DSN.

## Next

[Oracle](/showcase/oracle/) is the largest sister driver.

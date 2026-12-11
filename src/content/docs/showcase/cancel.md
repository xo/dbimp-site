---
title: A query that a deadline cancels
description: A context deadline stops a long ClickHouse query through a dbimp driver, and the same database handle then answers a new query. Program and recording.
---

The program sends a query that sleeps for three seconds and gives it half a second. It then checks the error and asks the same `*sql.DB` for `SELECT 1`.

::program{name="showcase/cancel"}

::cast[A deadline cancels the query]{name="cancel"}

## What the output says

The first line says that the error is a deadline error. The second line says that the call returned before the query could finish. The third line says that the handle still works.

The driver returned about one second after the deadline in the run that made this output. It waits for the cancel that it sends to the server, and the server finishes its current block first. [Context, cancel and timeouts](/concepts/context/) says what to rely on.

## Next

[A verbose error](/showcase/verbose-error/) shows what the driver reports when the server refuses a query.

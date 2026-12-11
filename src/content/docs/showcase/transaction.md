---
title: A rollback and a commit with a dbimp driver
description: A Go program starts a transaction on libSQL with database/sql, rolls it back, then commits. The row counts show how each ended. Program and recording.
---

The program uses the libSQL driver, which supports transactions. It begins one, inserts a row, counts inside the transaction, and rolls back. Then it does the same and commits.

::program{name="showcase/transaction"}

::cast[Rollback, then commit]{name="transaction"}

## What the output says

Inside a transaction the count is 1 both times. After the rollback it is 0, and after the commit it is 1. [Transactions](/concepts/transactions/) says which drivers support them.

## Next

[One program on three databases](/showcase/portable/) changes only the DSN.

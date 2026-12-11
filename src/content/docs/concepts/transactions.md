---
title: Transactions in dbimp drivers
description: Some dbimp drivers start real transactions with BeginTx and some have none, because their database has none over HTTP. Check the driver page first.
sidebar:
  order: 8
---

A database that speaks HTTP often has no session, and a transaction needs one. So the drivers differ. The page of each driver says in its section "Features and limits" whether it starts transactions, and the table of interfaces says why.

The drivers that start transactions include Couchbase, Neo4j, ArangoDB, Databend, libSQL, Avatica, Trino, Spanner and Exasol. The ClickHouse, rqlite and most search drivers have none. The generated pages hold the exact answer for each driver.

## A rollback and a commit

The [transaction showcase](/showcase/transaction/) uses libSQL. It begins a transaction, inserts a row, rolls back, and counts zero rows. Then it does the same and commits, and counts one row.

The context of `BeginTx` stays with the transaction until it ends, which is one of the few places where a dbimp driver keeps a context in a struct, as `database/sql` itself does.

## Next

[Run a database with dbrun](/concepts/dbrun/) starts a real server so that you can try this yourself.

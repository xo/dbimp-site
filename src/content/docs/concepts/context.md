---
title: Context, cancel and timeouts
description: Every dbimp driver stops work when its context ends. A deadline cancels the HTTP request and the server query, and the connection stays usable afterwards.
sidebar:
  order: 4
---

Every method of a dbimp driver takes a context and stops when the context ends. A cancel or a deadline reaches the HTTP request. The driver also asks the server to stop the query, where the database has a way to do that.

The program of the [showcase page for cancel](/showcase/cancel/) runs a query that sleeps for three seconds and gives it half a second. It prints that the error is a deadline error and that the same `*sql.DB` then answers a new query.

## What to rely on

- The error wraps `context.DeadlineExceeded` or `context.Canceled`, so `errors.Is` works.
- The driver does not call `context.Background` or `context.TODO`. It uses the context that you pass.
- A cancel on a connection leaves the pool usable. `database/sql` opens a new connection if it needs one.

## What to expect in time

A cancel is not instant for every database. In the run on this site, ClickHouse stopped about a second after the deadline, because the driver waits for the cancel that it sends and the server finishes the current block first. The program prints the verdict that the query stopped before it could finish, and not an exact time.

## Next

[Streaming rows](/concepts/rows/) shows how the driver reads a long result without holding it in memory.

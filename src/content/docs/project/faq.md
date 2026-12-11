---
title: Questions about dbimp drivers
description: Why dbimp drivers exist next to native drivers, whether they need cgo, what dbimp does not do, and how to report a problem. Short answers for Go programmers.
sidebar:
  order: 5
---

## Why not the native driver of the database?

A native driver is the better choice when one exists and fits your program. dbimp covers databases that have no driver for `database/sql`, or only a driver that is not idiomatic. A dbimp driver also gives the same shape to many databases: the same DSN form, options, errors and row rules. That is what usql and dbtpl need.

## Does a driver need cgo?

No driver in the dbimp module needs cgo. The sister drivers do not need cgo either. The ODBC driver needs a C driver manager installed on the machine, because it loads ODBC drivers at run time.

## Which Go version does it need?

The module documents Go 1.27. The install page says which release this site shows.

## Does it use HTTP for every database?

The drivers of the module do. Five sister drivers live in other modules, and some of them use other protocols. [The dbimp family](/concepts/family/) says which.

## Does it have a connection pool, an ORM or a query builder?

No. `database/sql` has the pool. A driver is a driver.

## Can I try a driver without an account?

Most drivers can run against a container that [dbrun](/concepts/dbrun/) starts. Hosted services need an account, and each driver page says so.

## How do I report a problem or ask a question?

Open a discussion in [the dbimp repository](https://github.com/xo/dbimp/discussions). For a problem with a page of this site, open a discussion in [the repository of the site](https://github.com/xo/dbimp-site/discussions).

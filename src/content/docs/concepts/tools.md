---
title: usql, dbtpl, dburl and dbmeta
description: dbimp drivers are the drivers that usql and dbtpl use. dburl parses the connection URL and dbmeta reads schemas. See how the xo tools fit together.
sidebar:
  order: 10
---

dbimp is one part of a family of tools from the `xo` organization. The drivers here do not depend on the other tools. The tools depend on the drivers.

- [usql](https://github.com/xo/usql) is a command line client for databases. It uses a dbimp driver where one replaces an older driver and a dependency.
- [dbtpl](https://github.com/xo/dbtpl) generates Go code from a database schema. It reaches a database through dbmeta.
- [dbmeta](https://github.com/xo/dbmeta) reads the metadata of a database, such as its tables and columns. It also holds `dbrun`, which starts the test servers. [Run a database with dbrun](/concepts/dbrun/) explains it.
- [dburl](https://github.com/xo/dburl) parses a connection URL and says which driver to load. It gives each driver its DSN as a URL whose scheme is the name of the driver.

## Why the dependency runs one way

A driver must work in a program that uses none of the tools. So the dbimp module never imports `dburl`, `dbmeta`, `usql` or `dbtpl`. It reads their source when it needs a fact and runs `dbrun` as a tool.

## Using a driver in usql

If a build of usql includes a dbimp driver, it connects with the same URL that `sql.Open` takes.

## Next

[The dbimp family](/concepts/family/) lists the five sister drivers.

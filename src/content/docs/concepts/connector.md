---
title: sql.Open and driver.Connector
description: Open a dbimp driver with sql.Open and a DSN, or build a driver.Connector and pass it to sql.OpenDB when your code owns the settings.
sidebar:
  order: 2
---

`database/sql` offers two ways to get a `*sql.DB`. A dbimp driver supports both.

`sql.Open(name, dsn)` looks the driver up by name and gives it the DSN. This is the common way, and the [first program](/start/first-program/) uses it.

`sql.OpenDB(connector)` takes a `driver.Connector`. A driver package builds one from a DSN, or from values that your code holds, and your code passes it on. The connector owns the settings, so no global state exists.

::program{name="concepts/connector"}

## When to use a connector

Use `sql.Open` when a string is enough. Use a connector when your program builds the settings in code, when it must not parse a string twice, or when a test needs to hand the driver a custom `http.RoundTripper`. Each driver page lists its constructors in the package documentation on pkg.go.dev.

A driver never reads configuration that your code did not give it. A setting is a value that the caller owns.

## Next

[Options per statement](/concepts/options/) changes one query, and not the whole connection.

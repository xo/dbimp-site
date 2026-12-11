---
title: A first program with a dbimp driver
description: A complete Go program that opens ClickHouse with database/sql, runs a query over HTTP and prints the rows. Includes a recording of a real run.
sidebar:
  order: 2
---

This program uses the ClickHouse driver, because ClickHouse starts in a container with one command. Any other driver of dbimp has the same shape. Only the import, the name and the DSN change.

The program opens the database, sends one query and prints each row. It reads the DSN from the environment variable `CLICKHOUSE_DSN`, so no password is in the file.

::program{name="start/first-program"}

To run it, you need a ClickHouse server. [Run a database with dbrun](/concepts/dbrun/) shows how to start one and how to set the variable.

::cast[A real run of the first program]{name="first-program"}

## What the program shows

The query asks for five rows. The driver sends it over HTTP and reads the answer one row at a time. `rows.Scan` converts each value to the Go type that you give it. [Values and types](/concepts/values/) lists what each column can scan into.

The program calls `rows.Err` after the loop. A network error in the middle of a result ends the loop, and `rows.Err` is the only place that reports it.

## Next

Read [how to choose a driver](/start/choose-a-driver/), or read [the DSN](/concepts/dsn/) to see what the string of `sql.Open` can hold.

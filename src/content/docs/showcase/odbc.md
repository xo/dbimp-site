---
title: ODBC types mapped to Go kinds
description: The odbc sister driver reads the types of a PostgreSQL ODBC driver and maps them to Go types such as apd decimals and dbimp dates. Program and output.
---

The program connects to PostgreSQL through its ODBC driver and runs one query with eleven columns. It prints the database type and the Go type of each value. The driver is the [odbc sister driver](/sisters/odbc/).

::program{name="showcase/odbc"}

::cast[ODBC types mapped to Go kinds]{name="odbc"}

## What the output says

The numeric column is a `*apd.Decimal`. The date, the time and the timestamp are `dbimp.Date`, `dbimp.LocalTime` and `dbimp.LocalDateTime`. The NULL is `nil`. These are the same kinds as in [values and Go types](/concepts/values/).

The machine that ran it needs a C ODBC driver manager and the ODBC driver of PostgreSQL. The recording ran against PostgreSQL 17 from dbrun.

## Back

[The showcase](/showcase/) lists every page.

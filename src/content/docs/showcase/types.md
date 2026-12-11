---
title: Decimals, dates, NULL and arrays in Go
description: One ClickHouse query shows the Go type that a dbimp driver returns for decimals, dates, timestamps, NULL, arrays, UUIDs and big integers. Program and recording.
---

The program runs one query with nine columns and prints the name, the database type, the Go type and the value of each.

::program{name="showcase/types"}

::cast[Nine columns, nine Go types]{name="types"}

## What the output says

The big decimal is a `*apd.Decimal` with all its digits. The date is a `dbimp.Date`, which has no zone. The timestamp is a `time.Time`. The NULL is `nil`. The array is a `[]interface {}`. The unsigned 64 bit integer is a `uint64`, so the largest value fits.

[Values and Go types](/concepts/values/) gives the rule behind each line.

## Next

[A round trip](/showcase/roundtrip/) writes values and reads them back.

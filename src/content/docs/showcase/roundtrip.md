---
title: A round trip of each type through placeholders
description: A dbimp program writes decimals, dates, times, NULL, strings and booleans to ClickHouse through placeholders and reads them back unchanged. With a recording.
---

The program creates a table, inserts one value of each type through a placeholder, reads the values back and compares them. It drops the table at the end. A type that a driver reads but cannot write would fail here.

::program{name="showcase/roundtrip"}

::cast[Six types written and read back]{name="roundtrip"}

## What the output says

Each line says `ok` for one type. A line that said anything else would show a value that changed on the way.

## Next

[A transaction](/showcase/transaction/) needs a driver that supports one.

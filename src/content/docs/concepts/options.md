---
title: Options per statement
description: Change one query of a dbimp driver with an option. Pass it as a statement argument or put it in the context with WithOptions. The later option wins.
sidebar:
  order: 3
---

Some settings belong to one statement, such as a timeout of the server, a database name or a read-only flag. A dbimp driver defines these as option functions, such as `clickhouse.WithParameter`.

There are two ways to apply an option.

1. Pass it as an argument of the statement, next to the placeholders. It applies to that statement only.
2. Put it in a context with the `WithOptions` function of the driver. It applies to every statement that uses that context.

If both are present, the argument comes later, so it wins. The program shows all three cases and a read-only option.

::program{name="concepts/options"}

The driver takes an option out of the argument list before it sends the placeholders, so an option does not change the numbering of your parameters.

Each driver page has a table of its options. The tables are made from the package of the driver, so they list what the code holds.

## Next

[Context, cancel and timeouts](/concepts/context/) covers the other thing that a context carries.

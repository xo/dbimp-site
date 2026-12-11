---
title: Errors, ErrVerbose and authentication
description: Errors of dbimp drivers wrap their cause. ErrVerbose prints the server message in the psql layout, and AuthenticationRefused tells a wrong login from a fault.
sidebar:
  order: 7
---

Every error reaches the caller, wrapped with `%w`. A caller can use `errors.Is` and `errors.As` on it.

A driver returns `driver.ErrBadConn` only when the connection is broken and the statement did not reach the server. Then `database/sql` tries again. In all other cases the error says what failed and does not trigger a second try.

## ErrVerbose

A database error carries more than one line: a code, a message, a position in the query and sometimes details. An error from a dbimp driver can print them in the layout of `psql`. The method is `ErrVerbose(query string) string`. Find it with `errors.As` and an interface of your own.

The [verbose error showcase](/showcase/verbose-error/) runs a bad query on ClickHouse and prints the verbose text, with the code, the details and the HTTP status.

## AuthenticationRefused

A wrong password is not a network fault. A driver marks it with `AuthenticationRefused()`, and the error also matches `errors.Is(err, dbimp.ErrAuthentication)`. A program can stop at once and tell the person to check the login, and not retry.

## Next

[Transactions](/concepts/transactions/) covers which drivers support them.

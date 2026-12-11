---
title: A verbose error and a refused login
description: A dbimp driver prints a database error in the psql layout with ErrVerbose, and marks a wrong password with AuthenticationRefused. Program and recording.
---

The program sends a query for a table that does not exist. It finds the `ErrVerbose` method with `errors.As` and prints the text. Then it opens the database with a wrong password and checks the two ways to tell that the login was refused.

::program{name="showcase/verbose-error"}

::cast[ErrVerbose and AuthenticationRefused]{name="verbose-error"}

## What the output says

The first block is the verbose text: the code and message, the detail line and the HTTP status. The text depends on the version of ClickHouse. The last two lines are `true`, because the wrong password matches both `errors.Is(err, dbimp.ErrAuthentication)` and the `AuthenticationRefused` interface.

[Errors, ErrVerbose and authentication](/concepts/errors/) explains both.

## Next

[Types](/showcase/types/) prints the Go type of each value.

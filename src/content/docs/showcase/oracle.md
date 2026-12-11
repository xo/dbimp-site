---
title: Oracle types and errors in Go
description: The oracle sister driver returns vectors, booleans and intervals as Go types, and prints Oracle errors in the psql layout with the line and a caret.
---

The program queries Oracle for a vector, a boolean, an interval, a timestamp and a NULL. Then it sends a bad query and prints the verbose error. The driver is the [oracle sister driver](/sisters/oracle/).

::program{name="showcase/oracle"}

## What the output says

The vector is a `[]float32`, the boolean is a `bool` and the interval is a `time.Duration`. The error shows the Oracle code, the line of the query and a caret under the place. It names the table with its owner, so the text does not depend on the login.

No recording exists for this program. It ran against `oracle-26ai` from dbrun, and the output above is from that run. The recorder of this site is able to record it, and the container is large.

## Next

[Cassandra](/showcase/cassandra/) pages through a thousand rows.

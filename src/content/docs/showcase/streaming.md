---
title: Streaming five million rows with bounded memory
description: A dbimp driver reads five million ClickHouse rows with a heap under 64 MiB. The program, a real recording and the measured result.
---

The program reads five million rows from ClickHouse, adds up one column, and checks the heap while it reads. A driver that held the whole result would need hundreds of megabytes. This one decodes one row at a time, so the heap stays small.

::program{name="showcase/streaming"}

::cast[Five million rows, read as a stream]{name="streaming"}

## What the output says

The program prints the number of rows, the sum, and whether the heap stayed under 64 MiB. In the run that made the expected output, the highest heap that the program sampled was about 3.9 MiB. The program samples every 100000 rows, and the number includes garbage that was not collected yet.

The result is true because the driver reads the HTTP body with a streaming decoder and hands out one row per call of `rows.Next`. [Streaming rows and column types](/concepts/rows/) gives the rules.

## Next

[A cancelled query](/showcase/cancel/) stops a long read before it ends.

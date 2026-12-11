---
title: Alibaba Cloud MaxCompute Go driver (database/sql over HTTP)
description: Alibaba Cloud MaxCompute Go driver for database/sql. Pure Go, standard library only, no cgo. Runs SQL over the REST API with HTTPS and XML, signed.
---
MaxCompute is a hosted data warehouse of Alibaba Cloud. The `maxcompute` driver is a pure Go `database/sql` driver that uses its REST API with HTTPS and XML. It registers the one name `maxcompute`.

::driver{name="maxcompute" part="start"}

## A working program

The program reads the DSN from the environment variable `MAXCOMPUTE_DSN` and opens it with the name `maxcompute`. It sends a SQL statement to your project and prints the rows.

::program{name="drivers/maxcompute"}

::driver{name="maxcompute" part="try"}

::driver{name="maxcompute" part="reference"}

## What is special about Alibaba Cloud MaxCompute

- MaxCompute is a hosted service and dbrun has no server for it. You need an Alibaba Cloud access key id, its secret, and a project. The DSN holds them as the user, the password and the path.
- A statement is an XML document, and the answer is XML with the result as CSV text. The driver types each column with the statement `EXPLAIN OUTPUT`.
- The driver signs each request with signature version 4 and sends it to the host of the DSN only. A key of the DSN that starts with `odps.` is a parameter of the server for every statement.
- The server binds nothing, so the driver writes each argument into the statement.
- The server cuts a result at 10,000 rows and gives no sign. Do not read a result of exactly that size as complete.
- The server has no transaction. `UPDATE`, `DELETE` and `MERGE` work only on a transactional table.

## Related drivers

- [Alibaba Cloud Tablestore](/drivers/tablestore/): another Alibaba service, with a binary encoding.
- [Apache Hive and Apache Impala](/drivers/hive/): a SQL dialect that MaxCompute is close to.
- [Amazon Athena](/drivers/athena/): a hosted engine with Hive style DDL.

Next: [Alibaba Cloud Tablestore](/drivers/tablestore/)

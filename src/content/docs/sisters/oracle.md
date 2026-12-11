---
title: Oracle Database Go driver (database/sql, pure Go)
description: Oracle Database Go driver for database/sql. Pure Go, no cgo, no Oracle client. A fork of go-ora in its own module. DSN, types, options and a program.
---
Oracle Database is a commercial SQL database. The `oracle` driver is a pure Go `database/sql` driver, and it is a fork of the `v3` code of `sijms/go-ora`. It is a sister of dbimp, in the separate module `github.com/xo/oracle`. It follows the conventions of [the dbimp family](/concepts/family/) and stays outside dbimp because of its size and complexity. It registers the one name `oracle`.

::driver{name="oracle" part="start"}

## A working program

The program reads the DSN from the environment variable `ORACLE_DSN` and opens it with the name `oracle`. It sends a statement to Oracle and prints the rows.

::program{name="drivers/oracle"}

::driver{name="oracle" part="try"}

::driver{name="oracle" part="reference"}

## What is special about Oracle Database

- The driver needs no C compiler and no Oracle client. It works with Oracle 11g, 18c, 19c, 21c, 23ai and 26ai, and with the Autonomous Database.
- The port is 1521 when the DSN names none. The path is the service name, and an instance name can follow it. The DSN has the keys `sid`, `descriptor`, `server`, `sslmode`, `wallet`, `auth` and `privilege`, among others. An unknown key is an error, and so is a key that appears twice, other than `server`.
- A user named `SYS` gets no privilege by its name. Write `privilege=sysdba`. The server reads a user name in upper case unless the name is quoted, as in SQL.
- A `NUMBER` with a scale of 0 and a precision of 18 or less is an `int64`. Any other `NUMBER` is an `*apd.Decimal` that holds every digit. A `DATE` and a `TIMESTAMP` give a `time.Time` in UTC, because the type holds no zone.
- The driver reads and binds `VECTOR`, `BOOLEAN`, `JSON`, LOBs, intervals, user defined types, collections and PL/SQL records. The `aq` package holds Advanced Queuing.
- A large LOB can be read in pieces. The option `WithLobFetch` with the value `LobFetchStream` fetches a locator, which you read with `NewReader`.
- The driver connects with TLS, a wallet, native network encryption, Kerberos, NTS or a token. The README of the driver says that the code is under rewrite.

## Related drivers

- [ODBC](/sisters/odbc/): reaches many databases through a driver manager.
- [Apache Cassandra and ScyllaDB](/sisters/cassandra/): wraps another driver, gocql.
- [Exasol](/drivers/exasol/): a SQL database inside dbimp, over a WebSocket.

Next: [ODBC](/sisters/odbc/)

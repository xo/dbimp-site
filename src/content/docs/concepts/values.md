---
title: Values and Go types
description: See which Go type a dbimp driver returns for each kind of database type. Decimals are apd, dates are dbimp types, NULL is nil, and one rule governs all drivers.
sidebar:
  order: 6
---

One rule decides the Go type of a value. A value has the Go type that fits the type that the database names for its column. A string column gives a string.

Each driver maps its types onto a shared list of kinds. A kind is a family of types that means the same in any database, such as an integer or a date. Then each kind has one Go type.

::kinds

## The types of the root package

Where Go has no fitting type, the root package holds one. `dbimp.Date`, `dbimp.LocalTime`, `dbimp.LocalDateTime`, `dbimp.OffsetTime` and `dbimp.Interval` stand for values with no zone or with a calendar length. Decimals are `*apd.Decimal` from `github.com/cockroachdb/apd/v3`, so no value loses digits to a float.

A UUID is `uuid.UUID`. A vector is `dbimp.Vector[T]`.

## See it run

The [types showcase](/showcase/types/) prints the Go type of nine columns from one query. The [round trip showcase](/showcase/roundtrip/) writes values through placeholders and reads them back.

## Next

Each driver page has a table that maps the wire types of its database onto the kinds.

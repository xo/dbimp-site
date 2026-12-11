---
title: About dbimp and this site
description: What dbimp is, which databases it covers and how this site is made. Facts come from the dbimp repository and from recordings of real runs.
sidebar:
  order: 1
---

dbimp is a Go module that holds `database/sql` drivers for databases with no idiomatic Go driver, and for groups of databases that can share one implementation. It is open source. The module is `github.com/xo/dbimp` and its source is on [GitHub](https://github.com/xo/dbimp).

The first drivers are clients for databases that take queries over HTTP or HTTPS. A query is SQL, a dialect like SQL, JSON, or another language that a person can type by hand. The module uses the standard library and one package for decimals.

## What this site is

This site shows each driver with its install line, its DSN, a program that runs, the types that it returns and the commands that start a test server. A script generates the facts of each driver from the module at the version that this site documents, so a driver page and the code cannot differ. The recordings are real runs, made by a script and not by hand. [Edit this site](/project/edit-this-site/) says how the site is built.

## The family

Five more drivers live in separate modules and follow the same conventions. [The dbimp family](/concepts/family/) lists them.

## Release notes

[The release notes](/project/releases/) list every release of dbimp.

## Questions

[The FAQ](/project/faq/) answers the question why a driver is here and not the native driver.

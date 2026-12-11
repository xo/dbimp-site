---
title: This site for coding agents
description: Every page of this site has a Markdown twin. llms.txt lists them and llms-full.txt holds them all in one file. Read the facts of dbimp drivers as plain text.
sidebar:
  order: 3
---

Every page of this site has a copy in Markdown. The address is the address of the page with `.md` at the end. A page at `/drivers/clickhouse/` has its twin at `/drivers/clickhouse.md`. Each page links to its twin with the text "View as Markdown".

Two files list them.

- [llms.txt](/llms.txt) is the index. It has one link for each page, with its description.
- [llms-full.txt](/llms-full.txt) holds every page in one file, in the order of the sidebar.

A twin names the address of its page in the second line, so a reader that fetched it knows the canonical address.

## What the twins hold

The twin of a page holds the same facts as the page. A directive of the page, such as a program, a driver table or a recording, becomes Markdown. A recording becomes the commands and the output that it showed. So an agent can read every program and every result without a browser.

## The facts come from the code

The tables of types, options and interfaces come from the packages of the drivers at the pinned version. For an answer about the API itself, read the documentation on [pkg.go.dev](https://pkg.go.dev/github.com/xo/dbimp).

## Rules of the repository

The repository of this site has an `AGENTS.md` file that holds the rules for an agent that edits it. [Edit this site](/project/edit-this-site/) summarizes them.

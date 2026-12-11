# Writing and changing pages

A page is a Markdown file in `src/content/docs/`. The folder is the group of the
sidebar. There are six groups: `start`, `concepts`, `drivers`, `sisters`,
`showcase` and `project`, and the home page `index.md`.

## The front matter

Every page has two fields that matter for search and for agents:

```yaml
---
title: ClickHouse Go driver (database/sql over HTTP)
description: One sentence, at most 160 characters, with the facts that a reader looks for.
---
```

- The title and the description of a page must differ from those of every other
  page. `scripts/check-dist.mjs` fails on a copy.
- A driver title has the form `<Database> Go driver (database/sql over HTTP)`.
  Starlight adds ` | dbimp`. A sister driver names what it is in the brackets.
- A description names `database/sql`, pure Go, HTTP and the database.
- Do not add meta keywords.

## Write in simple English

Load the `simple-english` skill first. Use short sentences, the active voice, `can`, `will` and `must`.
Do not write contractions, semicolons or em dashes. Use one word for one meaning. Do not use bold
for emphasis. A heading covers at least three sentences, except in a fixed
template.

## Directives

A directive is a line of its own that starts with two colons. It is the only way
to put more than Markdown in a page.

| Directive                                   | Shows                                                      |
| ------------------------------------------- | ---------------------------------------------------------- |
| `::program{name="start/first-program"}`     | the Go files of `tutorials/<name>/` and its `expected.txt` |
| `::cast[Caption]{name="first-program"}`     | the recording `public/casts/<name>.cast`, with its text    |
| `::driver{name="x" part="start"}`           | install, import and DSN of a driver                        |
| `::driver{name="x" part="try"}`             | the commands that start a test server with dbrun           |
| `::driver{name="x" part="reference"}`       | options, types, features, interfaces and links             |
| `::drivers` and `::drivers{group="sister"}` | the grid of drivers, of all, of dbimp or of the sisters    |
| `::kinds`                                   | the table of the kinds of type                             |
| `::releases{limit="10"}`                    | the release notes                                          |

`src/lib/expand.mjs` turns each directive into Markdown for the twins, and
`src/lib/directives.mjs` turns it into what the page shows. `cms/editor.js` is the editor
form. A new directive needs all three (D4).

## Facts come from the driver

Never type a DSN, an option, a type table, an interface or a release name. The
directives write them from `src/data/generated/`. If a fact is not there, add
it to `cmd/gen` or to BACKLOG.

## Programs

Each program a page shows is a folder of `tutorials/`. It must compile. A
program that needs no server runs in the tests. A program that needs one reads
`<NAME>_DSN`, and its `expected.txt` is the real output of a run (rule 6 of
AGENTS.md).

## Links

Link to a page with its root path and a final slash, such as
`/concepts/dsn/`. The build fails on a link to a page or an anchor that does
not exist. Never link to an image, a script or a style on another host.

## A new page

1. Write the file in the folder of its group.
2. Link to it from a page that a reader finds first, and from the page of the
   driver or the concept that it extends.
3. Run `bash scripts/precommit.sh`.

---
title: Edit this site
description: How to change the pages of the dbimp site, add a recording, regenerate the driver facts and run the checks. The pages are Markdown, and the checks must pass.
sidebar:
  order: 4
---

The site is a static Astro and Starlight site. Its pages are Markdown files in `src/content/docs`. The repository is [xo/dbimp-site](https://github.com/xo/dbimp-site).

## Change a page

Open the file of the page and edit it. Every page has a title and a description in its front matter, and both must be different from those of every other page. A person with write access can also use the web editor at `/admin/`, which edits the same files.

Any other person suggests a change, or reports a fault in a page, in the discussions of [the repository](https://github.com/xo/dbimp-site/discussions).

## The directives

A line that starts with two colons is a directive. It stands for generated text.

- `::program{name="start/first-program"}` shows the Go files of a tutorial and its output.
- `::cast[Caption]{name="first-program"}` shows a recording.
- `::driver{name="clickhouse" part="start"}` shows facts of a driver.
- `::drivers{group="sister"}` shows the grid of drivers.
- `::kinds` shows the table of kinds of type.
- `::releases` shows the release notes.

The editor and the code must change together. `cms/editor.js` and `src/lib/directives.mjs` hold the same list.

## Regenerate the facts

```sh
go run ./cmd/gen
go run ./cmd/gen -dbmeta ../dbmeta
```

The first line writes the data of the drivers from the modules that `tutorials/go.mod` pins. The second line also writes the data of dbrun from a checkout of dbmeta.

## Make a recording

A recording is a script in `recordings/`. `bash scripts/record.sh <name>` runs it in a real terminal. See `docs/RECORDING.md` in the repository.

## Check a change

```sh
bash scripts/precommit.sh
```

The script runs the Go tests, the formatter, the build and the checks of the built pages. A change is ready when its last line is `PASS`.

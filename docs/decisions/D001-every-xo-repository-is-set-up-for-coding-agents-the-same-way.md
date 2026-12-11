# D1. Every xo repository is set up for coding agents the same way

Status: Decided.

Every xo repository has `AGENTS.md` with the rules, and `CLAUDE.md` with one line, `@AGENTS.md`. The same two skills, `simple-english` and `go-pedantry`, are in `.agents/skills/` and `.claude/skills/`, with hashes in `skills-lock.json`. The root holds four documents, and the rest go under `docs/`. An agent stages changes and never commits unless a maintainer says so.

This repository follows the same setup as the sites of chromedp and usql.

# D18. The tutorials are a module, and they run for real

Status: Proposed.

Every Go program that a page shows is in `tutorials/`, a Go module of its own that pins the drivers. Each compiles, and each `expected.txt` is the output of a real run against a server from dbrun. A program with no real run has no `expected.txt`, and its page says so. The tests run the programs whose variable is set.

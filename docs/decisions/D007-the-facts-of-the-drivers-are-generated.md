# D7. The facts of the drivers are generated

Status: Proposed.

`cmd/gen` reads the drivers from the modules that `tutorials/go.mod` pins: the package comment, the option functions, the type and interface tables of `docs/<PRODUCT>.md` and the README of dbimp. For the four sister drivers it reads their own READMEs and documents. It writes `src/data/generated/drivers.json`. A second run with `-dbmeta` lists the releases of dbrun and writes `dbrun.json`. A third with `-releases` writes the release notes. The files are committed, so a build needs no network. A fact that the generator cannot read is a BACKLOG item.

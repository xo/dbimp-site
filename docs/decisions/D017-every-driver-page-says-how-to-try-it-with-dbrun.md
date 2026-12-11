# D17. Every driver page says how to try it with dbrun

Status: Proposed.

Each driver page has the section "Try it with dbrun", with the exact commands: clone dbmeta, set `DBMETA_OWNER_NAME=dbimp`, start the newest release, set the DSN variable, run the program, stop and remove the server. The release names, the tiers and the variable come from `dbrun list` through `cmd/gen`. A page says when dbrun cannot start the database, as for the hosted services.

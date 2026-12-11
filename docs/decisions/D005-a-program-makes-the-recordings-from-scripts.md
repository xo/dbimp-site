# D5. A program makes the recordings from scripts

Status: Proposed. Amended by D8.

A recording is made by `cmd/record` from a YAML script in `recordings/`. It runs a real shell in a pseudo-terminal, types each step, and writes an asciicast v2 file and a text file. The shell starts in `tutorials/` and gets the DSN of a test server in its environment, so the recording shows the real command and the real output. The recorder fails when a recording shows the value of one of those variables. A recording is never edited by hand.

---
tagline: Log to the terminal and to a file for each run, with one call.
---

Package logutil sets up Go's `log/slog` for a program that runs on your own
machine. One call, `logutil.Start`, has everything logged written as JSON both to
stdout, to watch, and to a file under `logs/` named after the time the program
started, to read back later. A run that crashed yesterday still has its log.

It depends on nothing but the standard library.

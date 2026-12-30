# 01: Fetch stage — download ptwiki dumps (CLI skeleton)

**What to build:** A single Go binary with subcommands for the pipeline stages. The `fetch` subcommand downloads the five required ptwiki dump files — the `page`, `pagelinks`, `categorylinks`, and `redirect` SQL dumps (gzipped) plus `pages-articles-multistream.xml.bz2` — for a given snapshot date into a local dump directory, with progress reporting during the transfer. It fails loudly on missing, incomplete, or corrupt files rather than continuing silently. The snapshot date is a parameter, not hardcoded.

**Blocked by:** None (can start immediately)

**Status:** ready-for-human

- [x] One Go binary exposes subcommands for the pipeline stages (fetch, build, import); unknown stages are rejected
- [x] `fetch` downloads all five dump files for the given snapshot from dumps.wikimedia.org into the dump directory
- [x] Snapshot date is a parameter (first target: `20261201`), not hardcoded
- [x] Progress reporting shows download progress for long transfers
- [x] Missing, truncated, or corrupt downloads cause a loud, non-zero failure — no silently partial dump directory
- [x] Re-running `fetch` against the same snapshot is safe (idempotent: skips or re-verifies existing files)
- [x] Verified against the real dumps: all five files present with plausible sizes

## Comments

- 2026-12-30: Implemented TDD-style in `internal/fetch` + `main.go`. All checklist items verified; real fetch of snapshot `20261201` completed (3.7 GiB, five files, no `.part` leftovers). Note: dumps.wikimedia.org rejects the default Go user agent with 403, so requests carry an identifying `brikipedia-mapper` user agent. `dumps/` is gitignored.
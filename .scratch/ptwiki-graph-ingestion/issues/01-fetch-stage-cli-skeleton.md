# 01: Fetch stage — download ptwiki dumps (CLI skeleton)

**What to build:** A single Go binary with subcommands for the pipeline stages. The `fetch` subcommand downloads the five required ptwiki dump files — the `page`, `pagelinks`, `categorylinks`, and `redirect` SQL dumps (gzipped) plus `pages-articles-multistream.xml.bz2` — for a given snapshot date into a local dump directory, with progress reporting during the transfer. It fails loudly on missing, incomplete, or corrupt files rather than continuing silently. The snapshot date is a parameter, not hardcoded.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] One Go binary exposes subcommands for the pipeline stages (fetch, build, import); unknown stages are rejected
- [ ] `fetch` downloads all five dump files for the given snapshot from dumps.wikimedia.org into the dump directory
- [ ] Snapshot date is a parameter (first target: `20261201`), not hardcoded
- [ ] Progress reporting shows download progress for long transfers
- [ ] Missing, truncated, or corrupt downloads cause a loud, non-zero failure — no silently partial dump directory
- [ ] Re-running `fetch` against the same snapshot is safe (idempotent: skips or re-verifies existing files)
- [ ] Verified against the real dumps: all five files present with plausible sizes
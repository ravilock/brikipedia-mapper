# 03: Excerpts — XML multistream parsing

**What to build:** The `build` subcommand additionally streams `pages-articles-multistream.xml.bz2` and enriches the CSV output: every Article node carries its **Excerpt** — the first paragraph reduced to plain text (wikilinks → display text; templates, references, tables, and coordinate markers removed) — and Main namespace pages that are **Disambiguation Pages** carry the disambiguation flag. Sequential streaming is sufficient; no random access needed. Everything is tested through the same single seam established in ticket 02.

**Blocked by:** 02

**Status:** ready-for-agent

- [ ] Excerpt extracted as the first paragraph of each Main namespace page
- [ ] Excerpt stripped to plain text: templates, references, tables, and coordinates removed; wikilinks reduced to display text
- [ ] Disambiguation Pages kept as Article nodes with the disambiguation flag set
- [ ] XML dump streamed — a 2.7 GiB bz2 file is never fully materialized in memory
- [ ] Progress reporting during the XML parse shows it is alive and how far along
- [ ] Fixture-tested through the single seam: Excerpt extraction and plain-text stripping, Disambiguation flagging, and corrupt/malformed dump handling fail loudly
- [ ] Corrupt or missing XML dump causes a loud failure, never a silently incomplete graph
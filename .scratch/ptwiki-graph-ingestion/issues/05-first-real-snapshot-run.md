# 05: First real snapshot run

**What to build:** Run the full pipeline end to end against the pinned snapshot `20261201` and verify the resulting graph is complete and queryable: ~1.3M Article nodes, Category nodes, and on the order of 10–20M edges. This is the milestone where the graph becomes a usable deliverable — a curiosity-style query (e.g. shortest path between two Brazilian topics, or a topic's categories and links) runs against real data.

**Blocked by:** 04

**Status:** ready-for-agent

- [ ] Full pipeline (fetch → build → import) runs against snapshot `20261201` on the target machine within its resources (31 GB RAM, 62 GB free disk)
- [ ] Article count is plausible (~1.3M Main namespace pages) and spot-checked against Wikipedia statistics
- [ ] Edge counts for LINKS_TO, IN_CATEGORY, and REDIRECTS_TO are plausible and spot-checked
- [ ] Excerpts and disambiguation flags present on sampled Article nodes
- [ ] A curiosity-style query demonstrates the graph is usable (e.g. traverse a topic's links and categories)
- [ ] Any deviations from the spec's scale assumptions are recorded back into the spec or as issue comments
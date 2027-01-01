# 05: First real snapshot run

**What to build:** Run the full pipeline end to end against the pinned snapshot `20261201` and verify the resulting graph is complete and queryable: ~1.3M Article nodes, Category nodes, and on the order of 10–20M edges. This is the milestone where the graph becomes a usable deliverable — a curiosity-style query (e.g. shortest path between two Brazilian topics, or a topic's categories and links) runs against real data.

**Blocked by:** 04

**Status:** ready-for-agent

- [x] Full pipeline (fetch → build → import) runs against snapshot `20261201` on the target machine within its resources (31 GB RAM, 62 GB free disk)
- [x] Article count is plausible (~1.3M Main namespace pages) and spot-checked against Wikipedia statistics
- [x] Edge counts for LINKS_TO, IN_CATEGORY, and REDIRECTS_TO are plausible and spot-checked
- [x] Excerpts and disambiguation flags present on sampled Article nodes
- [x] A curiosity-style query demonstrates the graph is usable (e.g. traverse a topic's links and categories)
- [x] Any deviations from the spec's scale assumptions are recorded back into the spec or as issue comments

## Snapshot 20261201 results

The full pipeline completed in 33 minutes 58 seconds. Fetch took 7 minutes 47 seconds to verify the existing dumps. Build took 25 minutes 4 seconds. Import and Neo4j startup took 66.83 seconds.

Neo4j returned the same counts as the CSV files.

| Nodes or relationships | Count |
|---|---:|
| Article | 2,028,653 |
| Category | 424,293 |
| LINKS_TO | 83,935,586 |
| IN_CATEGORY | 9,966,801 |
| REDIRECTS_TO | 837,077 |

The snapshot contained more Articles and relationships than the estimates of about 1.3 million Articles and 10 to 20 million relationships. The build skipped one XML Article without a matching SQL Article and kept 151 SQL Articles without XML content.


## Verification

The graph contains 1,191,293 non-redirect Articles and 837,360 redirect Articles. Portuguese Wikipedia reported about 1.19 million Articles in December 2026. MediaWiki excludes redirects from its Article count, and it may apply other criteria. The graph includes Main namespace redirects as Article nodes.

Sources: https://en.wikipedia.org/wiki/Portuguese_Wikipedia and https://www.mediawiki.org/wiki/Manual:Article_count

The relationship totals match the imported CSV counts. The SQL dumps confirm the sampled Recife to Pernambuco Link, the Recife membership in Fundações_no_Brasil_em_1537, and the Mercúrio_(desambiguação) Redirect to Mercúrio. These samples do not independently establish the total number of relationships.

A graph query returned Recife → Fundações_no_Brasil_em_1537 → 1537_no_Brasil through IN_CATEGORY relationships. Brasil, Pernambuco, and Recife have Excerpts and a false Disambiguation Page flag. Abel_(desambiguação) has an Excerpt and a true flag. The sampled Brasil and Recife Excerpts contain gaps where template content was removed. The 151 SQL Articles without matching XML content have an empty Excerpt and a false flag.

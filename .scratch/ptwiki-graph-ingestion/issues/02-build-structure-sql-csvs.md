# 02: Build structure — SQL dumps → graph CSVs

**What to build:** The `build` subcommand reads a dump directory and emits node and relationship CSVs ready for Neo4j bulk import: **Article** nodes (Main namespace only), **Category** nodes, and the edges `LINKS_TO` (Article→Article), `IN_CATEGORY` (both Article→Category and Category→Category hierarchy), and `REDIRECTS_TO` (always ingested). Only pages that exist as Article or Category get nodes: Links targeting redlinks or any non-Main-namespace page (files, talk, templates, …) are dropped. Parsing is streaming — files are read gzipped line by line and nothing multi-gigabyte is fully materialized. This ticket establishes the project's single test seam: the ingestion entry point that takes a dump directory and produces CSVs, tested with small handcrafted fixture dumps.

**Blocked by:** 01 (CLI skeleton to hang the subcommand on)

**Status:** ready-for-agent

- [x] `build` reads a dump directory and emits node + relationship CSVs for Neo4j bulk import
- [x] Article nodes only for Main namespace pages; Category nodes for categories
- [x] `LINKS_TO`, `IN_CATEGORY` (Article→Category and Category→Category), and `REDIRECTS_TO` edges emitted per the graph model
- [x] Links targeting redlinks or non-Main-namespace pages are dropped; no dangling edges
- [x] Streaming SQL INSERT parser handles MySQL string escaping (titles and values with quotes/backslashes survive)
- [x] All parsing/filtering tested through the single seam with handcrafted fixtures covering: Main-namespace filtering, redlink dropping, Redirect edge emission, Category→Category hierarchy, and escaped strings
- [x] Use testify/require only for test assertions; favor standard Go testing
- [x] Streaming verified: parsing a large gzipped SQL dump does not load it fully into memory

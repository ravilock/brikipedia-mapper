# Spec: ptwiki graph ingestion pipeline

Status: ready-for-agent

## Problem Statement

I want to make videos about curiosities of Brazil. To discover surprising connections between Brazilian topics, I need a graph of the Brazilian Portuguese Wikipedia (pt.wikipedia.org) that I can query — but no such graph exists. Crawling the live site is out of the question: it would take months for ~1.3M articles, is fragile, and gets rate-limited.

## Solution

A pure-Go ingestion pipeline that downloads the official Wikimedia dumps for ptwiki, parses them, and builds the full graph in a local Neo4j database running in Docker. Structure (Links, Categories, Redirects, page metadata) comes from the SQL-table dumps; Excerpts come from the pages-articles XML dump. One command ingests a snapshot; running it again against a newer snapshot fully rebuilds the graph. The graph is the deliverable — curiosity discovery and video tooling come later, in this same repo.

## User Stories

1. As a video producer, I want the complete pt.wikipedia graph loaded into a local Neo4j, so that I can run curiosity-discovery queries against it.
2. As a video producer, I want ingestion from official Wikimedia dumps, so that I get the entire wiki in one run without rate limits or months of crawling.
3. As a video producer, I want every Main namespace page as an **Article** node, so that the graph covers all of encyclopedia content.
4. As a video producer, I want each Article to carry its **Excerpt** (first paragraph, plain text), so that I can use it directly as narration material.
5. As a video producer, I want Excerpts stripped of templates, references, tables, and coordinate markers, so that narration text contains no markup garbage.
6. As a video producer, I want **Disambiguation Pages** kept but flagged, so that queries can exclude them by default without losing the data.
7. As a video producer, I want **Redirects** stored as edges and always ingested, so that I can toggle whether queries follow them at query time.
8. As a video producer, I want **Category** nodes with Article→Category memberships, so that I can group and traverse topics.
9. As a video producer, I want Category→Category hierarchy edges, so that I can ask "what broader topics does this belong to?".
10. As a video producer, I want **Link** edges (Article→Article) from the pagelinks table, so that I can discover connections between topics.
11. As a video producer, I want only real pages as nodes — redlinks and non-Main-namespace targets dropped — so that the graph contains no dangling or out-of-scope nodes.
12. As a video producer, I want the graph rebuilt from scratch per monthly snapshot, so that freshness never requires diff logic.
13. As a video producer, I want ingestion to complete in a reasonable time (bulk load, not hours of row-by-row inserts), so that rebuilding a snapshot is cheap.
14. As a video producer, I want Neo4j to run locally in Docker, so that there is no manual database installation or cloud dependency.
15. As a video producer, I want the whole pipeline in a single Go binary, so that running a new snapshot is one command.
16. As a video producer, I want to run the pipeline stages independently (fetch, parse/build, import), so that I can retry one stage without redoing the others.
17. As a video producer, I want progress reporting during long runs, so that I know a 2.7 GiB XML parse is alive and how far along it is.
18. As a video producer, I want the pipeline to fail loudly on corrupt or missing dump files, so that I never get a silently incomplete graph.
19. As a video producer, I want ingestion to be idempotent, so that re-running it against the same snapshot produces the same graph.
20. As a future maintainer, I want the dump-source decision recorded in an ADR, so that nobody re-litigates crawling vs dumps.
21. As a future maintainer, I want the graph schema (node types, edge types, properties) documented in the spec, so that query tooling built later matches what was ingested.
22. As a future maintainer, I want the pipeline tested through one high-level seam with fixture dumps, so that changes to parsers are caught without needing real multi-gigabyte dumps in CI.
23. As a future maintainer, I want the streaming parsers to handle MySQL escaping in the SQL dumps, so that titles and page text with quotes or escaped characters survive ingestion.
24. As a video producer, I want the first target snapshot to be a known, pinned dump date, so that I can reproduce the graph.

## Implementation Decisions

- **Source**: official Wikimedia dumps for ptwiki, per ADR 0001 (hybrid: SQL-table dumps for structure, `pages-articles-multistream.xml.bz2` for Excerpts). First pinned target: snapshot `20261201`.
- **Language**: pure Go, single module, single binary. No intermediate database (no MariaDB/MySQL staging).
- **Stages**, each independently runnable via CLI subcommand:
  1. *Fetch*: download the required dump files from dumps.wikimedia.org into a local dump directory.
  2. *Build*: parse dumps and assemble the graph model in memory/streaming; emit node/edge CSVs for bulk import.
  3. *Import*: invoke `neo4j-admin database import` against the local Docker Neo4j; the database must be stopped during the load.
- **SQL parsing**: a streaming parser for the `INSERT INTO ... VALUES (...)` statements in `page`, `pagelinks`, `categorylinks`, and `redirect` dumps, handling MySQL string escaping. Files are read gzipped, line by line; nothing is fully materialized in memory.
- **XML parsing**: the multistream XML dump is read as a stream; for each Main namespace page, the Excerpt is extracted as the first paragraph, reduced to plain text (wikilinks → display text; templates, references, tables, coordinates removed).
- **Graph model**:
  - Nodes: **Article** (Main namespace only; carries Excerpt and a Disambiguation Page flag) and **Category**. No other node types.
  - Edges: `LINKS_TO` (Article→Article), `IN_CATEGORY` (Article→Category and Category→Category), `REDIRECTS_TO` (always ingested; inclusion is a query-time toggle).
- **Filtering at ingestion**: only pages that exist as Article or Category get nodes; Links targeting redlinks, files, talk pages, templates, or any non-Main-namespace page are dropped. Redirects are never merged away.
- **Neo4j**: Community edition, local Docker container. Load path is CSV bulk import (`neo4j-admin database import`), not Bolt streaming inserts, because the rebuild-per-snapshot model makes DB downtime during load acceptable and bulk import finishes in minutes at 10–20M edges.
- **Snapshot strategy**: full rebuild per snapshot (drop and re-import). No incremental diffing.
- **Scale assumptions**: ~1.3M Articles, on the order of 10–20M edges; dumps total ~3.5 GiB compressed (largest: `pages-articles-multistream.xml.bz2` at 2.76 GiB). Target machine: 31 GB RAM, 62 GB free disk — all parsing must stream.

## Testing Decisions

- A good test asserts only external behavior: given a set of dump files, the pipeline produces the expected graph (nodes, edges, flags, properties) — never which parser function was called or how it internally buffers.
- **One seam**: the ingestion entry point that takes a directory of dump files and produces the graph/CSV output. All parsing, filtering, and Excerpt extraction are tested through it.
- Fixtures are small handcrafted dump snippets (a handful of pages, Links, category memberships, Redirects, one Disambiguation Page, one redlink, one XML article body with templates/references), stored as testdata.
- Fixture coverage must include: Main-namespace filtering, redlink/non-Main-namespace target dropping, Disambiguation flagging, Redirect edge emission, Category→Category hierarchy, Excerpt extraction and plain-text stripping, and MySQL-escaped strings.
- The Neo4j import stage is not unit-tested (thin shell-out to `neo4j-admin`); it is verified manually or via an optional Docker-gated integration check on the first real run.
- Prior art: none — the repo is a clean slate. Standard Go testing with handcrafted fixtures; use testify/require only for test assertions.

## Out of Scope

- Curiosity discovery tooling and video generation — deferred by explicit decision; will be revisited later in this same repo once the graph exists.
- Query tooling, APIs, or visualization of the graph.
- Incremental snapshot updates / diffing between snapshots.
- Live crawling or MediaWiki API ingestion (rejected in ADR 0001).
- Non-Main-namespace content (files, templates, talk pages, help pages, …).
- Other language Wikipedias.
- Remote or production Neo4j deployment.

## Further Notes

- The dump-source decision and its rejected alternatives live in `docs/adr/0001-hybrid-dump-ingestion.md`; domain vocabulary (Article, Category, Link, Redirect, Excerpt, Disambiguation Page, Main namespace, Curiosity) is defined in `GLOSSARY.md` — use these terms consistently.
- Wikimedia publishes monthly snapshots; the pipeline should accept a snapshot date/dump directory rather than hardcoding `20261201` once the first run works.
- `bz2` multistream XML allows random access per stream, but sequential streaming is sufficient for the build stage; do not add complexity for random access unless a stage requires it.
- Redirect-toggle semantics are query-time behavior and belong to the future curiosity tooling, not to ingestion — ingestion always stores them.
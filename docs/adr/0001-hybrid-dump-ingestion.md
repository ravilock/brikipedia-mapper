# Hybrid ingestion from Wikimedia SQL-table and XML dumps

Structure (links, categories, redirects, page metadata) is ingested from the official ptwiki SQL-table dumps (`pagelinks`, `categorylinks`, `redirect`, `page`), and page text (Excerpts) from `pages-articles-multistream.xml.bz2`. A pure-Go pipeline parses these directly instead of crawling the live site or the API.

## Considered Options

- **Live crawling (colly/API)** — the original prototype approach. Rejected: rate limits, fragility, no bulk access to link/category tables, and months of crawling to cover ~1.3M articles.
- **XML dumps only** — works, but requires parsing full wikitext to recover links and categories, which the SQL tables already provide pre-extracted and cleaned.

## Consequences

- The pipeline depends on the MySQL dump format (`INSERT INTO ...` statements), which Wikimedia has kept stable for years but is not a formal API.
- One snapshot per run; the graph is rebuilt from a dated dump rather than incrementally updated.
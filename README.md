# Brikipedia Mapper

Fetch a snapshot with `go run . fetch -snapshot 20261201 -dir dumps`.
Build graph CSV files with `go run . build -dir dumps -out csv`. The dump directory must contain one snapshot with the `page`, `linktarget`, `pagelinks`, `categorylinks`, `redirect` SQL dumps, and the `pages-articles-multistream.xml.bz2` dump. Run `fetch` again to download `linktarget` if the directory contains an older set of dumps.

The build writes `articles.csv`, `categories.csv`, `links.csv`, `category-links.csv`, and `redirects.csv`. The CSV headers describe the Neo4j IDs, labels, and relationship types. Titles use the dump's underscore format. Articles include an Excerpt and a Disambiguation Page flag. The build reports XML progress in compressed bytes.

The SQL `page` dump determines which Articles enter the graph. The build joins XML content by page ID. If an Article has no matching XML record, its Excerpt is empty and its Disambiguation Page flag defaults to false. The build skips XML Articles without a matching SQL Article and reports counts for both kinds of mismatch.

## Import into Neo4j

Install Docker with the Compose plugin, then build the graph CSV files. Run `make import` to replace the local Neo4j database with those CSV files. The import stops Neo4j and starts it after the bulk load succeeds. If the load fails, Neo4j stays stopped. The previous database may already be overwritten, so fix the error and run the import again.

Use `make up` to start Neo4j and `make stop` to stop it. `make rebuild` runs the same full import as `make import`. Set `CSV_DIR` if the CSV files are in a different directory, for example `make import CSV_DIR=/path/to/csv`. You can also run `go run . import -dir /path/to/csv` directly.

The Compose service stores the database in a Docker volume. Neo4j Browser listens at `http://localhost:7474`, and Bolt listens at `localhost:7687`. Authentication is disabled by default for this local service. To enable it on a new volume, set `NEO4J_AUTH` before starting the service, for example `NEO4J_AUTH=neo4j/your-password make up`. Neo4j keeps existing credentials in its volume.

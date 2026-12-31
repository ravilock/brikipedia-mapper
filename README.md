# Brikipedia Mapper

Fetch a snapshot with `go run . fetch -snapshot 20261201 -dir dumps`.
Build graph CSV files with `go run . build -dir dumps -out csv`. The dump directory must contain one snapshot with the `page`, `linktarget`, `pagelinks`, `categorylinks`, `redirect` SQL dumps, and the `pages-articles-multistream.xml.bz2` dump. Run `fetch` again to download `linktarget` if the directory contains an older set of dumps.

The build writes `articles.csv`, `categories.csv`, `links.csv`, `category-links.csv`, and `redirects.csv`. The CSV headers describe the Neo4j IDs, labels, and relationship types. Titles use the dump's underscore format. Articles include an Excerpt and a Disambiguation Page flag. The build reports XML progress in compressed bytes.

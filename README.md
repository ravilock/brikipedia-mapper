# Brikipedia Mapper

Fetch a snapshot with `go run . fetch -snapshot 20261201 -dir dumps`.
Build graph CSV files with `go run . build -dir dumps -out csv`. The dump directory must contain one snapshot with the `page`, `linktarget`, `pagelinks`, `categorylinks`, and `redirect` SQL dumps. Run `fetch` again to download `linktarget` if the directory contains an older set of dumps.

The build writes `articles.csv`, `categories.csv`, `links.csv`, `category-links.csv`, and `redirects.csv`. The CSV headers describe the Neo4j IDs, labels, and relationship types. Titles use the dump's underscore format. Excerpts and Disambiguation Page flags are part of a later stage.

# 04: Import stage — bulk load into Docker Neo4j

**What to build:** The `import` subcommand loads the CSVs from `build` into a local Neo4j Community database running in Docker, using `neo4j-admin database import` bulk loading. The database is stopped during the load. Loading follows full-rebuild semantics: the previous database is dropped and re-imported, so re-running the same snapshot produces the same graph (idempotent). Everything needed to run the database — container definition and lifecycle — is driven by a docker-compose setup, and common operations (bring the database up, stop it, run the import, wipe and rebuild) are exposed through Makefile targets so the whole stage is one or two easy commands. The import stage is not unit-tested (thin shell-out); it is verified manually.

**Blocked by:** 02, 03

**Status:** ready-for-agent

- [x] docker-compose definition runs Neo4j Community locally with the volume/layout the import expects
- [x] Makefile targets cover the stage's operations: start/stop the database, run the import, wipe-and-rebuild — no manual container fiddling required
- [x] `import` stops the database, runs `neo4j-admin database import` on the build CSVs, and brings the database back up
- [x] Full-rebuild semantics: loading drops the previous database, so re-running against the same snapshot is idempotent
- [x] Import completes in minutes for 10–20M edges (bulk load, not row-by-row inserts)
- [x] Verified manually on fixture-scale CSVs: node/edge counts in the database match the CSVs

The full import for snapshot `20261201` loaded 94,739,464 relationships. The CLI took 66.83 seconds, including starting Neo4j.

A separate Compose project imported fixture CSVs with two Articles, two Categories, and four relationships. A second import removed an added test node and restored those counts. The full snapshot run used the repository Compose definition and produced the counts recorded in ticket 05.

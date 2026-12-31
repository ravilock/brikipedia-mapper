CSV_DIR ?= csv
COMPOSE_FILE ?= compose.yaml

.PHONY: up stop import rebuild

up:
	docker compose -f "$(COMPOSE_FILE)" up -d neo4j

stop:
	docker compose -f "$(COMPOSE_FILE)" stop neo4j

import:
	go run . import -dir "$(CSV_DIR)" -compose "$(COMPOSE_FILE)"

rebuild: import

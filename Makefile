COMPOSE = docker compose --env-file .env -f deploy/compose/compose.yaml

.PHONY: setup config up down ps logs isolation

setup:
	./scripts/setup-local-env.sh

config:
	$(COMPOSE) config --quiet

up:
	$(COMPOSE) up -d --wait

down:
	$(COMPOSE) down

ps:
	$(COMPOSE) ps

logs:
	$(COMPOSE) logs --tail=100

isolation:
	./scripts/check-db-isolation.sh

PG_CONTAINER := maglev-pg
PG_USER      := maglev
PG_PASSWORD  := maglev
PG_DB        := maglev

.PHONY: db-up db-down db-reset db-psql

db-up:
	docker run -d --name $(PG_CONTAINER) \
		-e POSTGRES_USER=$(PG_USER) \
		-e POSTGRES_PASSWORD=$(PG_PASSWORD) \
		-e POSTGRES_DB=$(PG_DB) \
		-p 5432:5432 \
		-v "$(CURDIR)/migrations:/docker-entrypoint-initdb.d:ro" \
		postgres:17

db-down:
	docker rm -f $(PG_CONTAINER)

db-reset: db-down db-up

db-psql:
	docker exec -it $(PG_CONTAINER) psql -U $(PG_USER) -d $(PG_DB)

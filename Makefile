STACK    := maglev
SERVICES := gateway rebalancer storagenode
VOLUMES  := postgres_data storage_a storage_b storage_c storage_d storage_e

.PHONY: build up down clean reset status

build:
	for svc in $(SERVICES); do \
		docker build -f deploy/docker/$$svc.Dockerfile -t maglev/$$svc:dev . || exit 1; \
	done

up:
	docker stack deploy --prune -c deploy/stack.yml $(STACK)

down:
	-docker stack rm $(STACK)
	@while docker ps -q -f name=$(STACK)_ | grep -q .; do sleep 1; done

clean: down
	@sleep 3
	-docker volume rm $(addprefix $(STACK)_,$(VOLUMES))

reset: build clean up

status:
	docker service ls -f name=$(STACK)_

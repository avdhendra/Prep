.PHONY: all build up down logs

all: build up

build:
	docker compose build --no-cache

up:
	docker-compose up 

down:
	docker compose down -v --remove-orphans

logs:
	docker compose logs -f --tail=100
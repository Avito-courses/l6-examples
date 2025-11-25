include .env
export $(shell sed 's/=.*//' .env)

.PHONY: fmt, clean, migrate, up

clean:
	rm -rf ./bin

fmt:
	go fmt ./...

up:
	docker-compose up -d

down:
	docker-compose down -v

migrate:
	goose -dir ./migrations postgres postgresql://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):$(POSTGRES_PORT)/$(POSTGRES_DB) up

migrate-redo:
	goose -dir ./migrations postgres postgresql://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):$(POSTGRES_PORT)/$(POSTGRES_DB) redo

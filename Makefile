.PHONY: help dev up down build clean logs test

help:
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@echo '  dev          Start development environment with hot reload'
	@echo '  up           Start all services in detached mode'
	@echo '  down         Stop all services'
	@echo '  build        Rebuild all containers'
	@echo '  clean        Stop services and remove volumes'
	@echo '  logs         Follow logs from all services'
	@echo '  logs-api     Follow logs from API service only'
	@echo '  test         Run tests'
	@echo '  psql         Connect to PostgreSQL database'
	@echo '  redis-cli    Connect to Redis CLI'

dev:
	docker-compose -f docker-compose.dev.yml up

up:
	docker-compose -f docker-compose.dev.yml up -d

down:
	docker-compose -f docker-compose.dev.yml down

build:
	docker-compose -f docker-compose.dev.yml build

clean:
	docker-compose -f docker-compose.dev.yml down -v

logs:
	docker-compose -f docker-compose.dev.yml logs -f

logs-api:
	docker-compose -f docker-compose.dev.yml logs -f api

test:
	cd backend && go test ./...

psql:
	docker-compose -f docker-compose.dev.yml exec postgres psql -U devuser -d lifestyle_db

redis-cli:
	docker-compose -f docker-compose.dev.yml exec redis redis-cli

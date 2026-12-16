.DEFAULT_GOAL := help

.PHONY: help setup demo seed up down logs ps frontend

help:
	@echo "make setup     Create missing local env files and validate Compose"
	@echo "make demo      Start backend, install frontend dependencies and run Vite"
	@echo "make seed      Load test data after demo startup"
	@echo "make frontend  Run Vite with the local API"
	@echo "make up        Start backend"
	@echo "make down      Stop backend"
	@echo "make logs      Follow backend logs"
	@echo "make ps        Show backend status"

setup:
	node scripts/setup.mjs
	cd backend && docker compose config --quiet

demo: up
	cd frontend && npm ci
	$(MAKE) frontend

seed:
	curl -fsS --retry 10 --retry-delay 3 --retry-connrefused --max-time 5 http://127.0.0.1:8080/ready
	$(MAKE) -C backend seed-dev DEV_SEED=1

frontend: export VITE_API_MODE := real
frontend: export API_PROXY_TARGET := http://127.0.0.1:8080
frontend:
	cd frontend && npm run dev -- --strictPort

up down logs ps:
	$(MAKE) -C backend $@

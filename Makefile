.PHONY: help up down restart logs ps build seed clean

help: ## Mostra esta mensagem de ajuda
	@echo "Comandos disponíveis:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

up: ## Sobe todos os containers
	docker-compose up -d
	@echo "✅ Containers iniciados!"
	@echo "🌐 Frontend: http://localhost:3000"
	@echo "🔧 Backend:  http://localhost:8080"
	@echo "📚 API Docs: http://localhost:8080/swagger/index.html"

down: ## Para todos os containers
	docker-compose down
	@echo "✅ Containers parados!"

restart: ## Reinicia todos os containers
	docker-compose restart
	@echo "✅ Containers reiniciados!"

logs: ## Mostra os logs de todos os containers
	docker-compose logs -f

logs-backend: ## Mostra os logs do backend
	docker-compose logs -f backend

logs-frontend: ## Mostra os logs do frontend
	docker-compose logs -f frontend

logs-db: ## Mostra os logs do banco de dados
	docker-compose logs -f postgres

ps: ## Lista todos os containers
	docker-compose ps

build: ## Rebuild de todos os containers
	docker-compose build
	@echo "✅ Containers rebuildados!"

seed: ## Executa o seed do banco de dados
	cd backend-go && go run scripts/seed.go
	@echo "✅ Seeds executados!"

clean: ## Remove todos os containers, volumes e redes
	docker-compose down -v
	@echo "✅ Containers, volumes e redes removidos!"

setup: ## Setup completo: build, up e seed
	@echo "🔨 Building containers..."
	docker-compose build
	@echo "🚀 Starting containers..."
	docker-compose up -d
	@echo "⏳ Waiting for database to be ready..."
	@sleep 5
	@echo "🌱 Running seeds..."
	cd backend-go && go run scripts/seed.go
	@echo ""
	@echo "============================================================"
	@echo "✅ SETUP COMPLETO!"
	@echo "============================================================"
	@echo ""
	@echo "📧 CREDENCIAIS DE ACESSO:"
	@echo "   Admin: admin@incident.com / admin123"
	@echo "   User:  user@incident.com / user123"
	@echo ""
	@echo "🌐 URLS DE ACESSO:"
	@echo "   Frontend: http://localhost:3000"
	@echo "   Backend:  http://localhost:8080"
	@echo "   API Docs: http://localhost:8080/swagger/index.html"
	@echo ""
	@echo "💡 DICA: Use 'make logs' para ver os logs dos containers"
	@echo "============================================================"

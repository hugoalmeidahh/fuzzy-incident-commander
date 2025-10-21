#!/bin/bash

set -e

echo ""
echo "╔════════════════════════════════════════════════════════════════╗"
echo "║                                                                ║"
echo "║         🎯 INCIDENT COMMANDER - INICIANDO... 🚀              ║"
echo "║                                                                ║"
echo "╚════════════════════════════════════════════════════════════════╝"
echo ""

# Verifica se Docker está instalado
if ! command -v docker &> /dev/null; then
    echo "❌ Docker não está instalado. Por favor, instale o Docker primeiro."
    exit 1
fi

# Verifica se Docker Compose está instalado
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose não está instalado. Por favor, instale o Docker Compose primeiro."
    exit 1
fi

echo "📦 Verificando imagens Docker..."
docker-compose build --no-cache

echo ""
echo "🚀 Iniciando containers..."
docker-compose up -d

echo ""
echo "⏳ Aguardando serviços ficarem prontos..."
sleep 15

echo ""
echo "🌱 Executando migrations e seeds..."
docker exec incident_commander_backend go run /app/migrations/../scripts/seed.go || echo "⚠️  Seeds já foram executados anteriormente"

echo ""
echo "╔════════════════════════════════════════════════════════════════╗"
echo "║                                                                ║"
echo "║            ✅ INCIDENT COMMANDER ESTÁ PRONTO! 🎉              ║"
echo "║                                                                ║"
echo "╚════════════════════════════════════════════════════════════════╝"
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "📧 CREDENCIAIS DE ACESSO"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "👤 ADMINISTRADOR:"
echo "   📧 Email:    admin@incident.com"
echo "   🔑 Senha:    admin123"
echo ""
echo "👤 USUÁRIO COMUM:"
echo "   📧 Email:    user@incident.com"
echo "   🔑 Senha:    user123"
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "🌐 URLs DE ACESSO"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "   🎨 Frontend:  http://localhost:3000"
echo "   ⚙️  Backend:   http://localhost:8080"
echo "   📚 API Docs:  http://localhost:8080/swagger/index.html"
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "💡 DICA: Use as credenciais acima para fazer login no sistema!"
echo ""
echo "📋 Comandos úteis:"
echo "   • Ver logs:        make logs"
echo "   • Parar serviços:  make down"
echo "   • Reiniciar:       make restart"
echo "   • Ver ajuda:       make help"
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""


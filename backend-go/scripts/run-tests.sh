#!/bin/bash

# Script para executar testes E2E
# Uso: ./scripts/run-tests.sh [módulo]

set -e

# Cores
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}🧪 Executando testes E2E...${NC}\n"

# Verificar se a aplicação está rodando
if ! curl -s http://localhost:8080/health > /dev/null; then
    echo -e "${RED}❌ Erro: A aplicação não está rodando na porta 8080${NC}"
    echo -e "${YELLOW}💡 Execute 'make run' em outro terminal primeiro${NC}"
    exit 1
fi

echo -e "${GREEN}✅ Aplicação está rodando${NC}\n"

# Executar testes
if [ -z "$1" ]; then
    echo -e "${YELLOW}📦 Executando todos os testes...${NC}\n"
    go test -v ./tests/modules/...
else
    echo -e "${YELLOW}📦 Executando testes do módulo: $1${NC}\n"
    go test -v ./tests/modules/ -run "Test$1"
fi

echo -e "\n${GREEN}✅ Testes concluídos!${NC}"


#!/bin/bash

set -e

echo "🌱 Iniciando seeds do banco de dados..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go não está instalado. Por favor, instale o Go primeiro."
    exit 1
fi

# Run seeds
go run scripts/seed.go

echo "✅ Seeds executados com sucesso!"


#!/bin/bash

set -e

echo "🔄 Executando migrations..."

# Verifica se o arquivo de migração existe
if [ ! -f "migrations/001_create_users_table.up.sql" ]; then
    echo "❌ Arquivo de migração não encontrado!"
    exit 1
fi

# Executa migrations
for migration in migrations/*.up.sql; do
    echo "📝 Executando: $(basename $migration)"
    psql -U postgres -d incident_commander -f "$migration"
done

echo "✅ Migrations executadas com sucesso!"

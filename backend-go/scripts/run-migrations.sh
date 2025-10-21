#!/bin/bash

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}🗄️  Running database migrations...${NC}\n"

# Check if psql is installed
if ! command -v psql &> /dev/null; then
    echo -e "${RED}❌ psql is not installed. Please install PostgreSQL client.${NC}"
    exit 1
fi

# Database connection string
DB_URL="postgresql://postgres:postgres@localhost:5432/incident_commander?sslmode=disable"

# Run migrations in order
MIGRATIONS_DIR="migrations"

for migration in $(ls ${MIGRATIONS_DIR}/*.up.sql | sort); do
    migration_name=$(basename $migration)
    echo -e "${YELLOW}📝 Running migration: ${migration_name}${NC}"
    
    if psql $DB_URL -f $migration > /dev/null 2>&1; then
        echo -e "${GREEN}✅ Migration ${migration_name} completed successfully${NC}"
    else
        echo -e "${RED}❌ Migration ${migration_name} failed${NC}"
        exit 1
    fi
done

echo -e "\n${GREEN}✨ All migrations completed successfully!${NC}\n"


#!/bin/bash

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}🚀 Setting up Incident Commander Backend...${NC}\n"

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo -e "${RED}❌ Go is not installed. Please install Go 1.21 or higher.${NC}"
    exit 1
fi

echo -e "${GREEN}✅ Go is installed: $(go version)${NC}\n"

# Download dependencies
echo -e "${YELLOW}📦 Downloading dependencies...${NC}"
go mod download
if [ $? -eq 0 ]; then
    echo -e "${GREEN}✅ Dependencies downloaded successfully${NC}\n"
else
    echo -e "${RED}❌ Failed to download dependencies${NC}"
    exit 1
fi

# Run go mod tidy
echo -e "${YELLOW}🔧 Running go mod tidy...${NC}"
go mod tidy
if [ $? -eq 0 ]; then
    echo -e "${GREEN}✅ Go mod tidy completed successfully${NC}\n"
else
    echo -e "${RED}❌ Failed to run go mod tidy${NC}"
    exit 1
fi

# Create .env file if it doesn't exist
if [ ! -f .env ]; then
    echo -e "${YELLOW}📝 Creating .env file...${NC}"
    cp env.example .env
    echo -e "${GREEN}✅ .env file created${NC}\n"
    echo -e "${YELLOW}⚠️  Please edit .env file with your configuration${NC}\n"
else
    echo -e "${GREEN}✅ .env file already exists${NC}\n"
fi

# Build the application
echo -e "${YELLOW}🔨 Building application...${NC}"
go build -o bin/incident-commander ./cmd
if [ $? -eq 0 ]; then
    echo -e "${GREEN}✅ Build completed successfully${NC}\n"
else
    echo -e "${RED}❌ Build failed${NC}"
    exit 1
fi

echo -e "${GREEN}✨ Setup completed successfully!${NC}\n"
echo -e "${YELLOW}To run the application:${NC}"
echo -e "  ${GREEN}make run${NC} or ${GREEN}./bin/incident-commander${NC}\n"


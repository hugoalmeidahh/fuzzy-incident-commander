# Documentos de Padrões - Backend Go

Esta pasta contém os documentos de padrões e boas práticas adaptados para o backend em Go.

## Documentos Disponíveis

### 1. [Estrutura do Projeto](./01-ESTRUTURA-PROJETO.md)
- Organização de pastas e arquivos
- Convenções de nomenclatura
- Estrutura de módulos
- Estrutura de pacotes (pkg/)

### 2. [Convenções de Nomenclatura](./02-CONVENCOES-NOMENCLATURA.md)
- Padrões para banco de dados (PostgreSQL)
- Padrões para código Go
- Padrões para APIs (JSON)
- Mapeamento entre banco e código

### 3. [Handlers e Services](./03-HANDLERS-SERVICES.md)
- Responsabilidades dos Handlers
- Responsabilidades dos Services
- Exemplos de implementação
- Boas práticas

### 4. [Autenticação JWT](./04-AUTENTICACAO-JWT.md)
- Basic Auth para APIs internas
- Bearer JWT para APIs BFFs
- Criptografia AES-256-CBC
- Fingerprint do dispositivo
- Implementação completa

### 5. [Tratamento de Erros](./05-TRATAMENTO-ERROS.md)
- Estrutura de erros personalizados
- Classes de erro padrão
- Middleware de tratamento de erros
- Logs estruturados
- Boas práticas

### 6. [DTOs](./06-DTOS.md)
- DTOs de entrada (Input DTOs)
- DTOs de saída (Output DTOs)
- Validação e transformações
- Exemplos de uso

### 7. [Boas Práticas SOLID](./07-BOAS-PRATICAS-SOLID.md)
- Princípios SOLID
- Clean Code
- Estruturas de decisão
- Injeção de dependências
- Exemplos práticos

### 8. [Security Guidelines](./08-SECURITY.md)
- Visão geral do sistema de auditoria
- Riscos e vetores de ataque
- Estratégias de segurança por camadas
- Controles implementados
- Roadmap de segurança

### 9. [Security Implementation](./09-SECURITY-IMPLEMENTATION.md)
- Input Validation implementado
- Prepared Statements implementado
- Output Encoding implementado
- Testes de segurança realizados
- Arquivos criados e modificados

## Como Usar

1. **Leia os documentos na ordem** para entender a arquitetura completa
2. **Consulte os exemplos** ao implementar novas funcionalidades
3. **Siga os padrões** definidos em cada documento
4. **Atualize os documentos** quando necessário

## Observações

- Estes documentos foram adaptados de padrões Node.js/NestJS para Go
- Mantenha os padrões consistentes em todo o projeto
- Use os exemplos como referência, mas adapte conforme necessário
- Documente desvios dos padrões quando necessário

## Contribuindo

Ao adicionar novos padrões ou modificar existentes:

1. Atualize o documento correspondente
2. Adicione exemplos práticos
3. Mantenha a consistência com os outros documentos
4. Atualize este README se necessário


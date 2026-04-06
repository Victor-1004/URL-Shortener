# URL Shortener API 🔗

Um serviço robusto e escalável de encurtamento de URLs desenvolvido em Go, utilizando arquitetura em camadas com Clean Architecture principles. Este projeto demonstra boas práticas de desenvolvimento backend, incluindo tratamento de cache, persistência de dados e design patterns profissionais.

## 📋 Sumário do Conteúdo

- [Visão Geral](#visão-geral)
- [Arquitetura](#arquitetura)
- [Tecnologias](#tecnologias)
- [Estrutura do Projeto](#estrutura-do-projeto)
- [Requisitos](#requisitos)
- [Instalação](#instalação)
- [Configuração](#configuração)
- [Como Usar](#como-usar)
- [Endpoints da API](#endpoints-da-api)
- [Design Patterns](#design-patterns)
- [Performance e Escalabilidade](#performance-e-escalabilidade)
- [Boas Práticas Implementadas](#boas-práticas-implementadas)

---

## 🎯 Visão Geral

O **URL Shortener** é uma API REST que permite criar URLs curtas a partir de URLs longas e redirecionar para os URLs originais. O serviço inclui:

- ✅ Encurtamento de URLs com códigos únicos
- ✅ Redirecionamento automático
- ✅ Rastreamento de cliques
- ✅ Cache distribuído com Redis
- ✅ Persistência em banco de dados PostgreSQL
- ✅ Expiração automática de URLs
- ✅ Logging estruturado
- ✅ Health check endpoint
- ✅ Validação de requisições

---

## 🏗️ Arquitetura

O projeto segue os princípios de **Clean Architecture** com uma estrutura bem definida em camadas:

```
┌─────────────────────────────────────────────┐
│          Presentation Layer                  │
│        (Gin HTTP Framework)                  │
│      - URL Handlers                          │
│      - Route Registration                    │
└──────────────┬──────────────────────────────┘
               │
┌──────────────▼──────────────────────────────┐
│         Application Layer                    │
│      (Service/Use Cases)                     │
│      - URLService                           │
│      - Business Logic                       │
│      - Cache Management                     │
└──────────────┬──────────────────────────────┘
               │
┌──────────────▼──────────────────────────────┐
│           Domain Layer                       │
│      (Entities & Interfaces)                │
│      - URL Entity                           │
│      - Service Interface                    │
│      - Repository Interface                 │
└──────────────┬──────────────────────────────┘
               │
┌──────────────▼──────────────────────────────┐
│      Infrastructure Layer                    │
│    (Data Access & External Services)        │
│      - Repository (GORM)                    │
│      - Database (PostgreSQL)                │
│      - Cache (Redis)                        │
│      - Config Management                    │
└─────────────────────────────────────────────┘
```

### Fluxo de Dados

**Criação de URL Curta:**
```
POST /shorten
    ↓
Handler (Validation) → Service (Business Logic) → Repository (Save)
    ↓
    └→ Cache (Redis) ← Direct Access
    ↓
Response (Short URL)
```

**Redirecionamento:**
```
GET /:shortCode
    ↓
Handler → Service (Read from Cache first)
    ├→ Cache Hit: Return URL + Increment Clicks
    └→ Cache Miss: Query DB + Update Cache + Increment Clicks
    ↓
HTTP 301 Redirect to Original URL
```

---

## 🛠️ Tecnologias

### Linguagem & Runtime
- **Go 1.25.5** - Linguagem compilada, alta performance e concorrência

### Web Framework
- **Gin** (v1.12.0) - Framework HTTP rápido e minimalista para Go
  - Roteamento eficiente
  - Middleware suporte
  - JSON binding automático
  - Validação integrada

### Banco de Dados & ORM
- **PostgreSQL** - Banco de dados relacional robusto
- **GORM** (v1.25.x) - ORM para Go com suporte a migrations
  - Queries type-safe
  - Hooks de lifecycle
  - Validação em modelo

### Cache
- **Redis** - Cache em memória de alta performance
- **redis/go-redis** (v9.18.0) - Client Go para Redis
  - Operações atômicas
  - Suporte a Lua scripts
  - Connection pooling

### Logging
- **Uber Zap** (v1.27.1) - Logger estruturado e de alta performance
  - Logging síncrono e assíncrono
  - Múltiplos níveis de severidade
  - Suporte a structured logging

### Utilities
- **UUID** (google/uuid v1.6.0) - Geração de UUIDs para IDs únicos
- **Godotenv** (v1.5.1) - Carregamento de variáveis de ambiente
- **YAML** (goccy/go-yaml) - Parsing de arquivos YAML

---

## 📁 Estrutura do Projeto

```
url-shortener/
├── bin/
│   └── api                          # Executável compilado
├── cmd/
│   └── api/
│       └── main.go                  # Ponto de entrada da aplicação
├── internal/
│   ├── config/
│   │   └── config.go               # Configurações da aplicação
│   ├── database/
│   │   ├── db.go                   # Conexão com PostgreSQL
│   │   └── cache/
│   │       └── redis.go            # Configuração do Redis
│   ├── entities/
│   │   └── url.go                  # Model URL (Entidade)
│   ├── handler/
│   │   └── url_handler.go          # HTTP Handlers (Controllers)
│   ├── interface/
│   │   └── url_interface.go        # Interfaces (Contracts)
│   ├── repositories/
│   │   └── url_repository.go       # Data Access Layer
│   ├── service/
│   │   └── url_service.go          # Business Logic
│   └── test/
│       └── url_test.go             # Testes unitários
├── go.mod                           # Dependências do projeto
└── README.md                        # Este arquivo
```

### Explicação das Camadas

#### `cmd/api/main.go` - Ponto de Entrada
- Inicialização da aplicação
- Carregamento de configurações
- Setup de dependências (DI)
- Registro de rotas

#### `internal/config/` - Configuração
- Estruturas de configuração
- Carregamento de variáveis de ambiente
- Validação de parâmetros

#### `internal/entities/` - Domínio
- Modelos de dados (Entidades)
- Lógica de domínio pura (sem dependências)
- Métodos de validação

#### `internal/handler/` - Apresentação
- Recebe requisições HTTP
- Valida entrada
- Chama serviços
- Formata respostas

#### `internal/service/` - Casos de Uso
- Implementa regras de negócio
- Orquestra repositórios e cache
- Gera códigos curtos
- Controla lógica de expiração

#### `internal/repositories/` - Acesso a Dados
- Abstração do banco de dados
- Operações CRUD
- Consultas específicas

#### `internal/interface/` - Contratos
- Interfaces Go (abstrações)
- Define contratos entre camadas
- Facilita testes e inversão de controle

---

## 📋 Requisitos

- **Go** >= 1.25.5
- **PostgreSQL** >= 12 (ou compatível)
- **Redis** >= 6.0 (ou compatível)
- **Docker** (opcional, para containerização)
- **Git**

---

## 🚀 Instalação

### 1. Clone o Repositório

```bash
git clone https://github.com/seu-usuario/url-shortener.git
cd url-shortener
```

### 2. Instale as Dependências

```bash
go mod download
go mod tidy
```

### 3. Configure o PostgreSQL

```bash
# Crie um banco de dados
createdb url_shortener

# Ou usando psql
psql -U postgres -c "CREATE DATABASE url_shortener;"
```

### 4. Configure o Redis

```bash
# Se usando Docker
docker run -d -p 6379:6379 redis:7-alpine

# Ou inicie o Redis localmente
redis-server
```

---

## ⚙️ Configuração

### Variáveis de Ambiente

Crie um arquivo `.env` na raiz do projeto:

```env
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=sua_senha
DB_NAME=url_shortener

# Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=

# Application Configuration
PORT=8080
URL_PREFIX=http://localhost:8080
```

### Estrutura de Diretórios de Configuração

```bash
# Desenvolvimento
.env
.env.local

# Production
.env.production
```

A aplicação carrega arquivos `.env` na seguinte ordem de prioridade:
1. `.env` (arquivo principal)
2. `../../.env` (nível acima)
3. `.env.local` (local overrides)

---

## 💻 Como Usar

### Compilar o Projeto

```bash
# Build para a arquitetura local
go build -o bin/api cmd/api/main.go

# Build otimizado para produção
go build -ldflags="-s -w" -o bin/api cmd/api/main.go
```

### Executar a Aplicação

```bash
# Desenvolvimento
go run cmd/api/main.go

# Production (usando executável compilado)
./bin/api
```

### Exemplos de Uso com cURL

#### Criar URL Curta

```bash
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.exemplo.com/pagina-muito-longa?parametro=valor"}'
```

**Resposta:**
```json
{
  "short_url": "http://localhost:8080/abc123"
}
```

#### Acessar URL Curta (Redirecionamento)

```bash
curl -L http://localhost:8080/abc123

# -L segue redirecionamentos automaticamente
```

#### Health Check

```bash
curl http://localhost:8080/health
```

**Resposta:**
```json
{
  "status": "healthy"
}
```

---

## 🔌 Endpoints da API

### POST `/shorten` - Criar URL Curta

Encurta uma URL longa.

**Request:**
```json
{
  "url": "https://exemplo.com/caminho-muito-longo?parametro1=valor1&parametro2=valor2"
}
```

**Response (200 OK):**
```json
{
  "short_url": "http://localhost:8080/abc123"
}
```

**Erro (400 Bad Request):**
```json
{
  "error": "url is required"
}
```

**Erro (500 Internal Server Error):**
```json
{
  "error": "failed to create short URL"
}
```

---

### GET `/:shortCode` - Redirecionar para URL Original

Redireciona para a URL original correspondente ao código curto.

**Response:**
- HTTP 301 Moved Permanently para a URL original
- Incrementa contador de cliques automaticamente

**Exemplo:**
```
GET /abc123
→ HTTP 301
→ Location: https://exemplo.com/caminho-muito-longo...
```

**Erro (404 Not Found):**
```json
{
  "error": "url not found"
}
```

---

### GET `/health` - Health Check

Verifica se a aplicação está rodando corretamente.

**Response (200 OK):**
```json
{
  "status": "healthy"
}
```

---

## 🎨 Design Patterns

### 1. **Repository Pattern**
Abstrai a camada de acesso a dados, permitindo trocar a implementação sem afetar a lógica de negócio.

```go
type URLRepository struct {
    db *gorm.DB
}

func (r *URLRepository) Create(url *URL) error
func (r *URLRepository) GetByShortCode(code string) (*URL, error)
```

### 2. **Service/Use Case Pattern**
Encapsula a lógica de negócio em serviços reutilizáveis.

```go
type URLService struct {
    config *Config
    repo   *URLRepository
    cache  *redis.Client
    logger *zap.Logger
}
```

### 3. **Dependency Injection**
As dependências são passadas via construtor, facilitando testes e desacoplamento.

```go
func NewURLService(config *Config, repo *URLRepository, cache *redis.Client, logger *zap.Logger) *URLService
```

### 4. **Handler/Controller Pattern**
Separa a lógica HTTP (request/response) da lógica de negócio.

```go
type URLHandler struct {
    service URLService
}

func (h *URLHandler) CreateShortURL(c *gin.Context)
func (h *URLHandler) Redirect(c *gin.Context)
```

### 5. **Interface Segregation**
Define contratos pequenos e específicos.

```go
type URLService interface {
    CreateShortURL(original string) (string, error)
    GetOriginalURL(code string) (*URL, error)
}
```

### 6. **Entity (Domain Model) Pattern**
Encapsula dados e comportamento do domínio.

```go
type URL struct {
    ID          uuid.UUID
    OriginalURL string
    ShortCode   string
    Clicks      int
    ExpiresAt   time.Time
}

func (u *URL) IsExpired() bool
func (u *URL) IncrementClicks()
```

---

## ⚡ Performance e Escalabilidade

### Estratégias Implementadas

#### 1. **Cache Multi-Nível**
- **Redis**: Cache em memória com TTL de 1 hora
- Reduz latência de consultas
- Diminui carga no banco de dados

#### 2. **Índices de Banco de Dados**
```go
ShortCode string `gorm:"uniqueIndex;not null"`  // Unique Index
```

#### 3. **Geração de UUID**
- UUIDs são gerados via `DEFAULT gen_random_uuid()`
- Evita contenção em sequências
- Permite paralelização

#### 4. **Logging Estruturado**
- Uber Zap usa buffers e encoding eficiente
- Não bloqueia thread da aplicação (async)

#### 5. **Connection Pooling**
- PostgreSQL: Automático via GORM
- Redis: Automático via go-redis

#### 6. **Validação em Múltiplas Camadas**
- Duplicação de verificação é intencional
- Cache → DB → Validation garante consistência

### Métricas Esperadas

- **Latência média**: < 50ms (com cache hit)
- **Throughput**: 1000+ req/s em hardware moderno
- **Memória**: ~20-50MB por instância

---

## ✅ Boas Práticas Implementadas

### 1. **Separation of Concerns**
Cada camada tem responsabilidade única e bem definida.

### 2. **Error Handling**
- Tratamento explícito de erros
- Logs estruturados de erros
- Mensagens amigáveis ao cliente

### 3. **Configuration Management**
- Variáveis de ambiente para diferentes ambientes
- Suporte a múltiplos arquivos `.env`
- Valores padrão por ambiente

### 4. **Logging Estruturado**
- Logs em JSON (produção)
- Correlação de requisições possível
- Múltiplos níveis (DEBUG, INFO, WARN, ERROR)

### 5. **Validação de Entrada**
- Validação em handler (camada de apresentação)
- Validação em service (camada de negócio)
- Defesa em profundidade

### 6. **UUIDs para IDs Primários**
- Evita colisões
- Permite replicação
- Não disclosa sequência de criação

### 7. **Índices de Banco de Dados**
- Unique index em `short_code` para performance
- Índices automáticos em chaves estrangeiras

### 8. **Versionamento de Dependências**
- `go.mod` e `go.sum` controlam versões exatas
- Reprodutibilidade garantida

### 9. **Health Check Endpoint**
- Permite monitoramento da aplicação
- Essencial para load balancers e orquestradores

### 10. **Expiração Automática de URLs**
- URLs expiram após 24 horas
- Validação em leitura
- Limpeza possível com job agendado (futuro)

---

## 🧪 Testing (Proposto)

```bash
go test ./internal/... -v -cover
```

Exemplo de teste:
```go
// internal/test/url_test.go
func TestURLExpiration(t *testing.T) {
    url := url.NewURL("https://example.com", "abc123")
    // Asserts...
}
```

---

## 📊 Diagrama de Sequência - Criar URL Curta

```
Client              Handler          Service           Repository      Redis
  │                   │                 │                   │            │
  ├──POST /shorten──→ │                 │                   │            │
  │                   │                 │                   │            │
  │             Validate JSON           │                   │            │
  │                   │                 │                   │            │
  │                   ├─CreateShortURL→ │                   │            │
  │                   │                 │                   │            │
  │                   │              Check Cache────────────────────────→ │
  │                   │                 │                   │            │
  │                   │              Generate Code          │            │
  │                   │                 │                   │            │
  │                   │          Check DB∃?─────────────────→ │          │
  │                   │                 │←──────Returns──────│           │
  │                   │                 │                   │            │
  │                   │              Save to DB─────────────→ │          │
  │                   │                 │←──Return OK────────│           │
  │                   │                 │                   │            │
  │                   │            Cache Result─────────────────────────→│
  │                   │←─Return Short URL────                │            │
  │                   │                                       │            │
  │←─200 + Short URL─ │                                       │            │
```

---

## 📊 Diagrama de Sequência - Redirecionar

```
Client              Handler          Service          Repository      Redis
  │                   │                 │                  │            │
  ├──GET /:code─────→ │                 │                  │            │
  │                   │                 │                  │            │
  │            Extract Param             │                  │            │
  │                   │                 │                  │            │
  │                   ├──GetOriginalURL─→ │                 │            │
  │                   │                 │                  │            │
  │                   │              Check Cache───────────────────────→ │
  │                   │                 │                  │    Hit?     │
  │                   │                 │←───Return URL────────────────→ │
  │                   │                 │                  │            │
  │                   │              (If miss)            │            │
  │                   │            Query DB────────────────→ │          │
  │                   │                 │←──Return URL──────│           │
  │                   │                 │                  │            │
  │                   │              Update Cache────────────────────→  │
  │                   │                 │                  │            │
  │                   │          Increment Clicks──────────→│           │
  │                   │←─Return URL Entity──────────       │           │
  │                   │                                    │           │
  │←─301 + Location──│                                    │           │
  │                                                        │           │
  └→ [Browser Redirect to Original URL]
```

---

## 🔐 Segurança (Considerações)

### Implementado
- Validação de entrada em múltiplas camadas
- UUID para evitar previsibilidade
- Expiração de URLs

### A Implementar
- Rate limiting por IP
- Autenticação/Autorização
- HTTPS enforcement
- CORS policies
- SQL injection prevention (GORM protege automaticamente)
- XSS protection

---

## 📈 Monitoramento Proposto

### Métricas
- Requisições por segundo (RPS)
- Latência (p50, p95, p99)
- Taxa de erro
- Cache hit ratio
- Conexões ativas

### Ferramentas Sugeridas
- Prometheus para coleta
- Grafana para visualização
- ELK Stack para centralized logging

---

## 🤝 Contribuições

Este é um projeto de portfólio. Contribuições são bem-vindas! 

1. Fork o repositório
2. Crie uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abra um Pull Request

---

## 📝 Licença

Este projeto está sob a licença MIT. Veja o arquivo `LICENSE` para mais detalhes.

---

## 👨‍💻 Autor

**Seu Nome**
- Portfolio: [seu-portfolio.com](https://seu-portfolio.com)
- LinkedIn: [seu-linkedin](https://linkedin.com/in/seu-linkedin)
- GitHub: [@seu-github](https://github.com/seu-github)

---

## 🙏 Agradecimentos

- Gin Framework pela excelente documentação
- Go community por ferramentas incríveis
- PostgreSQL e Redis pelas tecnologias robustas

---

## 📚 Referências Úteis

- [Go Official Documentation](https://golang.org/doc)
- [Gin Web Framework](https://gin-gonic.com)
- [GORM Documentation](https://gorm.io)
- [Redis Documentation](https://redis.io/documentation)
- [Clean Architecture - Robert C. Martin](https://blog.8thlight.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [PostgreSQL Best Practices](https://www.postgresql.org/docs/current/sql-syntax.html)

---

**Última atualização**: Abril 2026
**Versão**: 1.0.0

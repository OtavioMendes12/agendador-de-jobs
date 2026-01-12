# cron-service

Um microserviço em Go para agendar e executar jobs HTTP com cron (6 campos, inclui segundos), timezone, retries, histórico e observabilidade. Suporta SQLite por padrão e PostgreSQL via variáveis de ambiente.

---

## O que ele faz
- CRUD de jobs via API REST.
- Scheduler cron + timezone.
- Execução com timeout, retries e backoff simples.
- Histórico de execuções (status, duração, tentativa, response parcial, status code).
- Health/readiness endpoints e logs JSON.
- Dockerfile e docker-compose prontos.

## Arquitetura (camadas)
```
cmd/cron-service      # main
internal/config       # config/env
internal/domain       # entidades e interfaces
internal/http         # rotas, handlers, middlewares
internal/logger       # slog
internal/repository   # SQL, migrations
internal/scheduler    # cron + executor HTTP
internal/service      # regras de negócio
```
Stack: Go 1.21+, Gin, robfig/cron v3, slog, database/sql, SQLite/Postgres.

## Rodando rápido (SQLite)
```bash
go mod download
go run ./cmd/cron-service
```
API: http://localhost:8080

Com make:
```bash
make run
```

## Docker
SQLite:
```bash
make docker-up
```

Postgres:
```bash
docker-compose up cron-service-postgres postgres
```
Portas: 8080 (sqlite), 8081 (postgres)

## Ambiente
| Var                 | Default                  | Descrição                   |
|---------------------|--------------------------|-----------------------------|
| PORT                | 8080                     | Porta HTTP                  |
| DB_TYPE             | sqlite                   | sqlite ou postgres          |
| DB_PATH             | ./data/cron-service.db   | Caminho SQLite              |
| DB_HOST             | localhost                | Host Postgres               |
| DB_PORT             | 5432                     | Porta Postgres              |
| DB_USER             | cronuser                 | Usuário Postgres            |
| DB_PASSWORD         | cronpass                 | Senha Postgres              |
| DB_NAME             | cronservice              | Banco Postgres              |
| LOG_LEVEL           | info                     | debug, info, warn, error    |
| API_KEY_ENABLED     | false                    | Liga API Key                |
| API_KEY             | (vazio)                  | Valor da chave              |
| SHUTDOWN_TIMEOUT    | 30s                      | Timeout de shutdown         |
| MAX_CONCURRENT_JOBS | 10                       | Limite de jobs concorrentes |

## Endpoints
Jobs: POST/GET/GET:id/PUT:id/DELETE:id em `/v1/jobs`  
Execuções: `/v1/jobs/:id/executions`, `/v1/executions/recent`  
Health: `/healthz`, `/readyz`

### Exemplo de criação
```bash
curl -X POST http://localhost:8080/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Daily Backup",
    "schedule": "0 0 2 * * *",
    "timezone": "America/Sao_Paulo",
    "payload": {
      "method": "POST",
      "url": "https://api.example.com/backup",
      "headers": { "Authorization": "Bearer token123" },
      "body": "{\"action\":\"backup\"}"
    },
    "enabled": true,
    "max_retries": 3,
    "retry_backoff_seconds": 5,
    "timeout_seconds": 30
  }'
```

## Cron (6 campos, com segundos)
| Expressão      | Significado            |
|----------------|------------------------|
| 0 * * * * *    | A cada minuto          |
| 0 */5 * * * *  | A cada 5 minutos       |
| 0 0 * * * *    | A cada hora            |
| 0 0 9 * * *    | Todo dia às 9h         |
| 0 0 9 * * 1    | Segunda às 9h          |
| 0 0 0 1 * *    | Todo dia 1 do mês      |
| 0 */15 * * * * | A cada 15 minutos      |

## Autenticação (opcional)
```bash
export API_KEY_ENABLED=true
export API_KEY=minha-chave
curl -H "X-API-Key: minha-chave" http://localhost:8080/v1/jobs
```

## Execução e histórico
- Timeout por job.
- Retries com backoff.
- Registro de status (RUNNING, SUCCESS, FAILED, TIMEOUT), duração, tentativa, status code e corpo parcial.
- Evita execução concorrente do mesmo job no processo.

## Logs
JSON no stdout com `level`, `msg`, `job_id`, `execution_id`, `duration_ms`, etc.

## Testes e lint
```bash
make test
make lint
```

## Build
```bash
make build   # bin/cron-service
```

## Docker build
```bash
make docker-build
```

## Exemplos rápidos
- Listar jobs: `curl http://localhost:8080/v1/jobs`
- Execuções de um job: `curl http://localhost:8080/v1/jobs/1/executions`
- Execuções recentes: `curl http://localhost:8080/v1/executions/recent`
- Health: `curl http://localhost:8080/healthz`

---

Feito em Go para rodar leve e direto ao ponto.

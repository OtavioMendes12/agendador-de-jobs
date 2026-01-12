# Exemplos de Uso da API

Este arquivo contém exemplos práticos de como usar a API do Cron Service.

## Pré-requisitos

- Serviço rodando em `http://localhost:8080`
- Se a autenticação estiver habilitada, adicione `-H "X-API-Key: sua-chave"` em todos os comandos

## 1. Criar um Job - Execução a cada minuto

```bash
curl -X POST http://localhost:8080/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Health Check Minute",
    "schedule": "0 * * * * *",
    "timezone": "UTC",
    "payload": {
      "method": "GET",
      "url": "https://httpbin.org/get"
    },
    "enabled": true,
    "max_retries": 3,
    "retry_backoff_seconds": 5,
    "timeout_seconds": 30
  }'
```

## 2. Criar um Job - Execução a cada 5 minutos

```bash
curl -X POST http://localhost:8080/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Sync Data",
    "schedule": "0 */5 * * * *",
    "timezone": "America/Sao_Paulo",
    "payload": {
      "method": "POST",
      "url": "https://httpbin.org/post",
      "headers": {
        "Content-Type": "application/json"
      },
      "body": "{\"action\": \"sync\"}"
    },
    "enabled": true
  }'
```

## 3. Criar um Job - Execução diária às 2h da manhã

```bash
curl -X POST http://localhost:8080/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Daily Backup",
    "schedule": "0 0 2 * * *",
    "timezone": "America/Sao_Paulo",
    "payload": {
      "method": "POST",
      "url": "https://httpbin.org/post",
      "headers": {
        "Authorization": "Bearer token123",
        "Content-Type": "application/json"
      },
      "body": "{\"action\": \"backup\"}"
    },
    "enabled": true,
    "max_retries": 5,
    "retry_backoff_seconds": 10,
    "timeout_seconds": 60
  }'
```

## 4. Criar um Job - Toda segunda-feira às 9h

```bash
curl -X POST http://localhost:8080/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Weekly Report",
    "schedule": "0 0 9 * * 1",
    "timezone": "America/Sao_Paulo",
    "payload": {
      "method": "GET",
      "url": "https://httpbin.org/get?report=weekly"
    },
    "enabled": true
  }'
```

## 5. Listar todos os Jobs

```bash
curl http://localhost:8080/v1/jobs
```

## 6. Listar apenas Jobs habilitados

```bash
curl "http://localhost:8080/v1/jobs?enabled=true"
```

## 7. Listar Jobs com paginação

```bash
curl "http://localhost:8080/v1/jobs?limit=10&offset=0"
```

## 8. Buscar Job por ID

```bash
curl http://localhost:8080/v1/jobs/1
```

## 9. Atualizar um Job

```bash
curl -X PUT http://localhost:8080/v1/jobs/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Job Name",
    "enabled": false
  }'
```

## 10. Desabilitar um Job

```bash
curl -X PUT http://localhost:8080/v1/jobs/1 \
  -H "Content-Type: application/json" \
  -d '{
    "enabled": false
  }'
```

## 11. Atualizar Schedule de um Job

```bash
curl -X PUT http://localhost:8080/v1/jobs/1 \
  -H "Content-Type: application/json" \
  -d '{
    "schedule": "0 */10 * * * *"
  }'
```

## 12. Deletar um Job

```bash
curl -X DELETE http://localhost:8080/v1/jobs/1
```

## 13. Listar Execuções de um Job

```bash
curl "http://localhost:8080/v1/jobs/1/executions?limit=50&offset=0"
```

## 14. Listar Execuções Recentes (globais)

```bash
curl "http://localhost:8080/v1/executions/recent?limit=50"
```

## 15. Health Check

```bash
curl http://localhost:8080/healthz
```

## 16. Readiness Check

```bash
curl http://localhost:8080/readyz
```

## 17. Criar Job com PUT Request

```bash
curl -X POST http://localhost:8080/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Update Resource",
    "schedule": "0 0 * * * *",
    "timezone": "UTC",
    "payload": {
      "method": "PUT",
      "url": "https://httpbin.org/put",
      "headers": {
        "Content-Type": "application/json"
      },
      "body": "{\"id\": 123, \"status\": \"active\"}"
    },
    "enabled": true
  }'
```

## 18. Criar Job com DELETE Request

```bash
curl -X POST http://localhost:8080/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Cleanup Old Data",
    "schedule": "0 0 3 * * *",
    "timezone": "UTC",
    "payload": {
      "method": "DELETE",
      "url": "https://httpbin.org/delete",
      "headers": {
        "Authorization": "Bearer token123"
      }
    },
    "enabled": true
  }'
```

## 19. Criar Job que executa a cada 15 minutos

```bash
curl -X POST http://localhost:8080/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Quarterly Sync",
    "schedule": "0 */15 * * * *",
    "timezone": "UTC",
    "payload": {
      "method": "GET",
      "url": "https://httpbin.org/get"
    },
    "enabled": true
  }'
```

## 20. Criar Job que executa todo dia 1º de cada mês

```bash
curl -X POST http://localhost:8080/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Monthly Report",
    "schedule": "0 0 0 1 * *",
    "timezone": "America/Sao_Paulo",
    "payload": {
      "method": "POST",
      "url": "https://httpbin.org/post",
      "headers": {
        "Content-Type": "application/json"
      },
      "body": "{\"report\": \"monthly\"}"
    },
    "enabled": true
  }'
```

## Respostas de Exemplo

### Criar Job (Sucesso)
```json
{
  "id": 1,
  "name": "Health Check Minute",
  "schedule": "0 * * * * *",
  "timezone": "UTC",
  "payload": "{\"method\":\"GET\",\"url\":\"https://httpbin.org/get\"}",
  "enabled": true,
  "max_retries": 3,
  "retry_backoff_seconds": 5,
  "timeout_seconds": 30,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

### Listar Jobs
```json
{
  "jobs": [
    {
      "id": 1,
      "name": "Health Check Minute",
      "schedule": "0 * * * * *",
      "timezone": "UTC",
      "payload": "{\"method\":\"GET\",\"url\":\"https://httpbin.org/get\"}",
      "enabled": true,
      "max_retries": 3,
      "retry_backoff_seconds": 5,
      "timeout_seconds": 30,
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "count": 1
}
```

### Listar Execuções
```json
{
  "executions": [
    {
      "id": 1,
      "job_id": 1,
      "status": "SUCCESS",
      "attempt_number": 1,
      "start_time": "2024-01-15T10:30:00Z",
      "end_time": "2024-01-15T10:30:01Z",
      "duration_ms": 150,
      "status_code": 200,
      "created_at": "2024-01-15T10:30:00Z"
    }
  ],
  "count": 1
}
```

### Erro
```json
{
  "error": "invalid cron expression: expected exactly 6 fields, found 5"
}
```

# Chat Compatiable

OpenAI Responses API facade for Chat Completions compatible providers.

## Run the Go backend

```bash
export DEEPSEEK_API_KEY=your_api_key
go run ./cmd/server -addr :8080 -config config.example.json
```

Health check:

```bash
curl http://localhost:8080/healthz
```

List models:

```bash
curl http://localhost:8080/v1/models
```

Create a response:

```bash
curl http://localhost:8080/v1/responses \
  -H 'Content-Type: application/json' \
  -d '{
    "model": "codex-deepseek",
    "instructions": "You are helpful.",
    "input": "Say hello in one sentence."
  }'
```

Stream a response:

```bash
curl -N http://localhost:8080/v1/responses \
  -H 'Content-Type: application/json' \
  -d '{
    "model": "codex-deepseek",
    "input": "Count to three.",
    "stream": true
  }'
```

Retrieve a stored response:

```bash
curl http://localhost:8080/v1/responses/resp_xxx
```

Continue from a stored response:

```bash
curl http://localhost:8080/v1/responses \
  -H 'Content-Type: application/json' \
  -d '{
    "model": "codex-deepseek",
    "previous_response_id": "resp_xxx",
    "input": "Continue from the previous answer."
  }'
```

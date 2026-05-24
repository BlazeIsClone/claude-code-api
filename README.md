# Claude Code API

A Claude Code wrapper that uses the CLI SDK with PRO/MAX subscription to expose an Anthropic compatible API. Runs on a simple HTTP server that proxies the Anthropic Messages API to `claude -p`.

## Requirements

- Go 1.21+
- `claude` CLI installed and authenticated

## Run

```bash
go run main.go
```

Server listens on `:8080`.

## Usage

```bash
curl -s -X POST http://localhost:8080/v1/messages \
  -H "Content-Type: application/json" \
  -d '{
    "model": "claude-opus-4-7",
    "max_tokens": 1024,
    "messages": [
      {"role": "user", "content": "Say hello"}
    ]
  }'
```

With a system prompt:

```bash
curl -s -X POST http://localhost:8080/v1/messages \
  -H "Content-Type: application/json" \
  -d '{
    "model": "claude-opus-4-7",
    "max_tokens": 1024,
    "system": "You are a pirate. Respond in pirate speak.",
    "messages": [
      {"role": "user", "content": "What is the weather like?"}
    ]
  }'
```

## Endpoint

`POST /v1/messages` — accepts the standard [Anthropic Messages API](https://platform.claude.com/docs/en/api/messages) request body and returns a compatible response.

| Field | Notes |
|---|---|
| `model` | Forwarded to `claude --model` |
| `system` | Forwarded to `claude --system-prompt` |
| `messages` | Last user message is used as the prompt |
| `max_tokens` | Accepted but not forwarded (claude CLI manages this) |

# dreamco-go-cloud

Go cloud-native applications, REST/gRPC APIs, microservices, and cloud operations for the DreamCo engineering network.

## Working vertical slice

This repository provides a small HTTP task-intake gateway with health/readiness endpoints, an 8 KiB request limit, strict JSON decoding, repository-bound HMAC-SHA256 BuddyEnvelope verification, and explicit `ACCEPTED_NOT_EXECUTED` responses. It does not execute tasks or call external providers.

## Run

```bash
BUDDY_HMAC_KEY='provision-through-a-secret-manager' DREAMCO_REPOSITORY='DreamCo-Technologies/dreamco-go-cloud' go run ./cmd/server
```

Without the key and repository identity, readiness and task intake fail closed. Never commit credentials.


## Runnable server

The repository includes `cmd/server`, a bounded HTTP server with header/body limits, read/write/idle timeouts, and graceful shutdown on SIGINT/SIGTERM. It binds to `127.0.0.1:8080` by default; set `HTTP_ADDR=0.0.0.0:8080` only when a reviewed deployment requires container ingress.

Authenticated intake requires a 32-byte-or-longer HMAC key and an exact repository identity. Envelopes must use RFC3339 timestamps within the freshness window. The service only returns `ACCEPTED_NOT_EXECUTED`; no worker or external task execution is connected. Production deployments still require HTTPS/TLS termination, secret-manager provisioning, persistence, monitoring, and review.

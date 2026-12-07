# dreamco-go-cloud

Go cloud-native applications, REST/gRPC APIs, microservices, and cloud operations for the DreamCo engineering network.

## Working vertical slice

This repository provides a small HTTP task-intake gateway with health/readiness endpoints, an 8 KiB request limit, strict JSON decoding, repository-bound HMAC-SHA256 BuddyEnvelope verification, and explicit `ACCEPTED_NOT_EXECUTED` responses. It does not execute tasks or call external providers.

## Run

```bash
BUDDY_HMAC_KEY='provision-through-a-secret-manager' DREAMCO_REPOSITORY='DreamCo-Technologies/dreamco-go-cloud' go run ./cmd/server
```

Without the key and repository identity, readiness and task intake fail closed. Never commit credentials.

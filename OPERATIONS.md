# Operations

Cloud health and capability discovery API.

Buddy must discover this repository through dreamco-repo.json and a reviewed adapter. CI is validation-only and requires no credentials. No production deployment, hardware actuation, GPU workload, model training, or external write is enabled by default.

Local tests: go test ./... && go vet ./...

Release only after all CI checks pass, API contracts are reviewed, and the central registry pins the approved commit SHA.


## Buddy capability manifest

`.dreamco/capability.json` declares the current Go health and capability-discovery endpoints. The service does not yet accept specialist tasks, execute work for Buddy, or return signed task results; those functions remain pending central contract and adapter implementation.

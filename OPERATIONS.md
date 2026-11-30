# Operations

Cloud health and capability discovery API.

Buddy must discover this repository through dreamco-repo.json and a reviewed adapter. CI is validation-only and requires no credentials. No production deployment, hardware actuation, GPU workload, model training, or external write is enabled by default.

Local tests: go test ./... && go vet ./...

Release only after all CI checks pass, API contracts are reviewed, and the central registry pins the approved commit SHA.

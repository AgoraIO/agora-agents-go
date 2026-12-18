# Setup and tests

Use Go 1.21 or newer and Docker for the generated HTTP suite.
```sh
go mod download
go test ./agentkit ./v3
docker compose -f wiremock/docker-compose.test.yml up -d
# Wait for localhost:8080/__admin/mappings to respond.
go test ./...
go vet ./...
docker compose -f wiremock/docker-compose.test.yml down
```
Use a separate Compose project if another checkout is running. Port 8080 must be free. Tear down only the instance you started.

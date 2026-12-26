start:
	docker compose -f docker-compose.debug.yaml up -d

attach:
	docker exec -it gm-gateway-debug /bin/bash

mod:
	go mod tidy

run-watch:
	CompileDaemon -graceful-kill=true -build="go build -v -gcflags all=-N -o ./cmd/server/bin ./cmd/server/main.go" -command="dlv exec ./cmd/server/bin --listen=:2302 --headless=true --api-version=2 --accept-multiclient --continue"

run:
	go run ./cmd/server/main.go

# golangci-lint pin theo version, chạy qua `go run` nên không cài gì lên máy.
# Config ở .golangci.yml; lint toàn repo.
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0

fmt:
	$(GOLANGCI_LINT) fmt ./...

lint:
	$(GOLANGCI_LINT) run ./...

build:
	go build ./...

test:
	go test ./...

verify: lint build

# Run before merging: builds against the released gopkg and gm-core in go.mod, not
# the local ones go.work points at. Not part of verify, which must keep passing while
# a cross-repo change is still unreleased.
release-check:
	GOWORK=off go mod tidy -diff
	GOWORK=off go build ./...

# No gen-proto target here on purpose. Protos and generated code live in gm-core and
# nothing is ever generated into this repo, so the only honest place to run the
# generator is gm-core itself:
#
#   cd ../gm-core && make gen-proto   # needs buf on the host, not in this container
#
# In a task worktree go.work makes the change visible here straight away. Once gm-core
# is tagged: go get github.com/dangngochoainam/gm-core@<tag> && make release-check

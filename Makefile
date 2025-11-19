export

VERSION:="1.0.1"
GIT_REVISION?=`git rev-parse --short HEAD`
BUILD_DATE?=`date -u +%Y.%m.%d_%H:%M:%S`

.PHONY: help

help: ## Display this help screen
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

run: ### run app
	go mod tidy && go mod download && \
	go run ./cmd/app
.PHONY: run

linter-golangci: ### check by golangci linter
	golangci-lint -v run
.PHONY: linter-golangci

build: ### build app
	CGO_ENABLED=1 go build -ldflags "-s -w -X main.buildDate=$(BUILD_DATE) -X main.gitRevision=$(GIT_REVISION) -X main.version=$(VERSION)" -o ./mysql-test-application -v ./cmd/app

clean: ### delete temp files
	rm -f ./mysql-test-application

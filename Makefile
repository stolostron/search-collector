# Copyright (c) 2020 Red Hat, Inc.
# Copyright Contributors to the Open Cluster Management project

BINDIR ?= output
SONAR_GO_TEST_ARGS ?= ./...

.PHONY: deps
deps:
	go mod tidy

.PHONY: build
build:
	CGO_ENABLED=1 GOGC=25 go build -o $(BINDIR)/search-collector ./

.PHONY: build-linux
build-linux:
	make build GOOS=linux

.PHONY: lint
lint:
	GOPATH=$(go env GOPATH)
	curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b "${GOPATH}/bin" v2.15.0
	CGO_ENABLED=1 GOGC=25 golangci-lint run --timeout=3m
	gosec ./...
	
run:
	GOGC=25 go run -tags development main.go --v=2

run-race:
	GOGC=25 go run -tags development -race main.go --v=2

.PHONY: test
test:
	go test -tags development ./... -failfast

.PHONY: coverage
coverage:
	go test -tags development ./... -failfast -v -coverprofile cover.out
	go tool cover -html=cover.out -o=cover.html
	open cover.html

.PHONY: clean
clean::
	go clean
	rm -f cover*
	rm -rf ./$(BINDIR)
	rm -rf ./.vendor-new
	rm -rf ./vendor

# Build the docker image
docker-build: 
	docker build -f Dockerfile . -t search-collector

podman-build: 
	podman build -f Dockerfile . -t search-collector

show-metrics:
	curl -k http://localhost:5010/metrics

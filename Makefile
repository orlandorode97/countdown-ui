# Add command to build by operative system

SHELL := /bin/bash
BIN_DIR := $(CURDIR)/bin
PROJECTNAME=$(shell basename "$(PWD)")
PWD_PROJECT=$(shell pwd)
LDFLAGS="-w -X 'main.buildTime=$(shell date)' -X 'main.lastCommit=$(shell git rev-parse HEAD)' -X 'main.semanticVersion=$(shell git describe --tags --dirty=-dev)'"
GOOS=$(shell go env GOOS)
GOARCH=$(shell go env GOARCH)

export GOBIN := $(BIN_DIR)


## help: Get more info on make commands.
help: Makefile
	@echo " Choose a command run in "$(PROJECTNAME)":"
	@sed -n 's/^##//p' $< | column -t -s ':' |  sed -e 's/^/ /'
.PHONY: help

## build gofetch
build:
	@echo "--> Building countdown-ui binary for $(GOOS):$(GOARCH)"
	@if [ $(GOOS) = "windows" ]; then\
	  env CGO_ENABLED=1 go build -ldflags $(LDFLAGS) -o countdown-ui.exe .;\
  else\
	  env CGO_ENABLED=1 go build -ldflags $(LDFLAGS) -o countdown-ui .;\
  fi
	@echo "--> countdown-ui for $(GOOS):$(GOARCH) built at $(PWD_PROJECT)"

.PHONY: build

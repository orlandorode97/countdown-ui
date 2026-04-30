# Add command to build by operative system

PWD_PROJECT=$(shell pwd)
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
	  env CGO_ENABLED=1 go build -o countdown-ui.exe .;\
  else\
	  env CGO_ENABLED=1 go build -o countdown-ui .;\
  fi
	@echo "--> countdown-ui for $(GOOS):$(GOARCH) built at $(PWD_PROJECT)"

.PHONY: build

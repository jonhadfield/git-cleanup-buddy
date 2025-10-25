BINARY_NAME=git-cleanup-buddy
RELEASE_VER= $(shell git describe --tags --always --dirty)
GIT_COMMIT=$(shell git rev-parse --short HEAD)
BUILD_DATE=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS=-ldflags "-s -w -extldflags -static \
  -X '${MODULE_PATH}/${VERSION_PACKAGE}.Version=${RELEASE_VER}' \
  -X '${MODULE_PATH}/${VERSION_PACKAGE}.GitCommit=${GIT_COMMIT}' \
  -X '${MODULE_PATH}/${VERSION_PACKAGE}.BuildDate=${BUILD_DATE}'"
SHELL := /bin/sh
MODULE_PATH := github.com/jonhadfield/git-cleanup-buddy
VERSION_PACKAGE := internal/version

GO_MOD := $(shell go list -m)
MKFILE_PATH := $(abspath $(lastword $(MAKEFILE_LIST)))
MKFILE_DIR := $(dir $(MKFILE_PATH))
RELEASE_DIR := ${MKFILE_DIR}/dist
SRC_PATH := cmd/git-cleanup-buddy/main.go
TARGET := ${RELEASE_DIR}/${BINARY_NAME}

.PHONY: all build test clean docker release-docker mac-install

export GO111MODULE=on

all: ${TARGET}

${TARGET}: ${SRC_PATH}
	mkdir -p ${RELEASE_DIR}
	go mod tidy
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ${LDFLAGS} -o ${TARGET} ${SRC_PATH}

go-mod-tidy:
	go mod tidy

mac-install: go-mod-tidy
	mkdir -p ${RELEASE_DIR}
	go mod tidy
	CGO_ENABLED=0 go build ${LDFLAGS} -o ${TARGET} ${SRC_PATH}
	install ${TARGET} /usr/local/bin/${BINARY_NAME}

build: all

test: go-mod-tidy
	go test -gcflags=-l -cover -race ${TEST_FLAGS} -v ./...

find-updates:
	go list -u -m -json all | go-mod-outdated -update -direct

clean:
	@rm -rf ${RELEASE_DIR}

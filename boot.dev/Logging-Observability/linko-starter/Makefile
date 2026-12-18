# Makefile for linko-starter

GITSHA := $(shell git rev-parse HEAD)
BUILDTIME := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')


build:
	go build \
		-ldflags "-X boot.dev/linko/internal/build.GitSHA=$(GITSHA) -X boot.dev/linko/internal/build.BuildTime=$(BUILDTIME)" \
		-o linko

run:
	go run \
		-ldflags "-X boot.dev/linko/internal/build.GitSHA=$(GITSHA) -X boot.dev/linko/internal/build.BuildTime=$(BUILDTIME)" \
		.

clean:
	rm -f linko

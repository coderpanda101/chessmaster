include version.properties

ifeq ($(strip $(version)),)
$(error version.properties must define a non-empty version)
endif

.PHONY: build
build:
	go build -ldflags "-X main.version=$(version)" -o bin/chessmaster ./cmd/chess

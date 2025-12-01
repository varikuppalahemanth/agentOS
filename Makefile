# target: build

# Make uses cmd.exe on Windows
# ... existing code ...
ifeq ($(OS),Windows_NT)
SHELL := $(COMSPEC)
.SHELLFLAGS := /C
else
SHELL := /bin/sh
.SHELLFLAGS := -c
endif

# Default target
.DEFAULT_GOAL := help

# ... existing code ...
APP := agentOS
SRC_DIR := src
BUILD_DIR := build
DIST_DIR := dist
NPM ?= npm
# ... existing code ...

# Replace the existing 'build' target with OS-specific implementations
ifeq ($(OS),Windows_NT)
build:
	@if exist go.work ( \
		echo Using Go workspace 'go.work'... && \
		go build ./... \
	) else if exist go.mod ( \
		echo Building Go module at repository root... && \
		go build ./... \
	) else if exist package.json ( \
		echo No root go.mod/go.work found; checking for nested Go modules... && \
		for /f "delims=" %%G in ('dir /b /s go.mod 2^>nul') do ( \
			pushd "%%~dpG" && \
			echo Building Go module in "%%~dpG" && \
			go build ./... || exit /b 1 && \
			popd \
		) && \
		echo Running Node.js build... && \
		$(NPM) run build \
	) else ( \
		echo No recognized build configuration found (go.mod/go.work/package.json). && \
		echo If using Go, initialize a module with: go mod init <module-path> && \
		exit /b 1 \
	)
else
build:
	@if [ -f go.work ]; then \
		echo Using Go workspace 'go.work'... && \
		go build ./... ; \
	elif [ -f go.mod ]; then \
		echo Building Go module at repository root... && \
		go build ./... ; \
	elif [ -f package.json ]; then \
		echo No root go.mod/go.work found; checking for nested Go modules... && \
		find . -name go.mod -print0 2>/dev/null | while IFS= read -r -d '' mod; do \
			dir=$$(dirname "$$mod"); \
			echo Building Go module in "$$dir"; \
			( cd "$$dir" && go build ./... ) || exit 1; \
		done && \
		echo Running Node.js build... && \
		$(NPM) run build ; \
	else \
		echo No recognized build configuration found \(go.mod/go.work/package.json\). && \
		echo If using Go, initialize a module with: go mod init \<module-path\> && \
		exit 1 ; \
	fi
endif

# ... existing code ...

# Makefile for Claude Code Hooks Integration
# Go project with golangci-lint and standard Go tooling

.PHONY: lint test

# Lint target - receives FILE= argument with relative path to edited file
lint:
	@if [ -n "$(FILE)" ]; then \
		echo "Linting specific file: $(FILE)" >&2; \
		case "$(FILE)" in \
			*.go) \
				golangci-lint run $(FILE) && \
				gofmt -w $(FILE) ;; \
			*) \
				echo "No linting configured for $(FILE)" >&2 ;; \
		esac \
	else \
		echo "Linting all files" >&2; \
		golangci-lint run ./... && \
		gofmt -w .; \
	fi

# Test target - receives FILE= argument with relative path to edited file
test:
	@if [ -n "$(FILE)" ]; then \
		echo "Testing specific file: $(FILE)" >&2; \
		go test -v -race $(dir $(FILE)); \
	else \
		echo "Running all tests" >&2; \
		go test -v -race ./...; \
	fi
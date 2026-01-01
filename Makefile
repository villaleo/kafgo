.PHONY: run lint

run: lint
	./kafgo.sh

lint:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "'golangci-lint' not found"; \
	fi

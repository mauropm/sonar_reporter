.PHONY: build run test clean docker-build docker-run help

# Build the application
build:
	go build -o bin/sonar-reporter ./cmd/sonar-reporter/

# Run the application
run: build
	./bin/sonar-reporter

# Run tests
test:
	go test -v -cover ./...

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf reports/

# Build Docker image
docker-build:
	docker build -t sonar-reporter:latest .

# Run Docker container
docker-run: docker-build
	docker compose run --rm -it sonar-reporter

# Format code
fmt:
	go fmt ./...

# Run linter
lint:
	golangci-lint run ./...

# Run with specific parameters (example)
run-example:
	./bin/sonar-reporter \
		--url http://localhost:9000 \
		--project public-mx-api \
		--token "${SONAR_TOKEN}" \
		--output ./reports \
		--format markdown,json,html

# Help target
help:
	@echo "SonarQube Reporter - Makefile targets:"
	@echo ""
	@echo "  make build          - Build the application"
	@echo "  make run            - Build and run the application"
	@echo "  make test           - Run unit tests"
	@echo "  make clean          - Remove build artifacts"
	@echo "  make docker-build   - Build Docker image"
	@echo "  make docker-run     - Run Docker container"
	@echo "  make fmt            - Format Go code"
	@echo "  make lint           - Run linter (requires golangci-lint)"
	@echo "  make run-example    - Run with example parameters"
	@echo "  make help           - Show this help message"

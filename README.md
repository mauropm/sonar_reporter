# SonarQube Reporter

A production-quality Go application that connects to SonarQube, retrieves complete analysis data, and generates detailed, human-readable reports in multiple formats (Markdown, JSON, HTML).

## Features

- **Interactive CLI** with sensible defaults and environment variable support
- **Comprehensive API Integration** with SonarQube 26.8.0.126808
- **Automatic Discovery** of all available project metrics and issues
- **Professional Reports** in Markdown, JSON, and HTML formats
- **Executive Summary** with risk assessment and recommendations
- **Detailed Analysis** including:
  - Security vulnerabilities and hotspots
  - Reliability issues and bugs
  - Maintainability concerns and technical debt
  - Test coverage metrics
  - Code duplication analysis
  - Complexity metrics
  - Quality Gate status
- **Findings Aggregation** by:
  - Severity level
  - Issue type
  - Component/file
  - Rule
  - Trend analysis
- **Prioritized Remediation Plan** based on severity and impact
- **Docker Support** for containerized execution
- **Security-First Design** with proper credential handling

## Requirements

- Go 1.21 or later (for local development)
- Docker & Docker Compose (optional, for containerized usage)
- Access to a SonarQube 26.8.0.126808 instance
- SonarQube authentication token

## Installation

### From Source

```bash
git clone <repo-url>
cd sonar-reporter
go build -o sonar-reporter ./cmd/sonar-reporter/
```

### Using Make

```bash
make build
```

### Using Docker

```bash
docker build -t sonar-reporter:latest .
```

## Usage

### Interactive Mode (Default)

```bash
./sonar-reporter
```

The application will prompt you for:
1. SonarQube URL (default: `http://localhost:9000`)
2. Project key
3. Authentication token (hidden input)

### Non-Interactive Mode with CLI Flags

```bash
./sonar-reporter \
  --url http://localhost:9000 \
  --project public-mx-api \
  --token "$SONAR_TOKEN" \
  --output ./reports \
  --format markdown,json,html
```

### Using Environment Variables

```bash
export SONAR_URL=http://localhost:9000
export SONAR_TOKEN=your-token-here

./sonar-reporter
```

Then provide the project key when prompted.

### Docker Execution

```bash
docker compose run --rm -it sonar-reporter
```

Or with environment variables:

```bash
SONAR_TOKEN=your-token-here docker compose run --rm -it sonar-reporter
```

## Configuration

### CLI Flags

- `--url` - SonarQube server URL (default: `http://localhost:9000`)
- `--project` - SonarQube project key (required)
- `--token` - Authentication token (prompted if not provided)
- `--output` - Output directory for reports (default: `./reports`)
- `--format` - Output formats: `markdown`, `json`, `html` (default: `markdown,json,html`)
- `--verbose` - Enable verbose output
- `--no-color` - Disable colored output

### Environment Variables

- `SONAR_URL` - SonarQube server URL
- `SONAR_TOKEN` - Authentication token

## Report Formats

### Markdown Report

Human-readable report suitable for documentation and sharing.

Example: `public-mx-api-20260812-150405.md`

### JSON Report

Machine-readable format containing all data and analysis for integration with other tools.

Example: `public-mx-api-20260812-150405.json`

### HTML Report

Standalone interactive report with styling and visualization.

Example: `public-mx-api-20260812-150405.html`

## SonarQube Setup

### Creating an Authentication Token

1. Navigate to your SonarQube instance: `http://localhost:9000`
2. Click your avatar in the top-right corner
3. Select "My Account" → "Security"
4. Click "Generate Tokens"
5. Enter a token name (e.g., "sonar-reporter")
6. Click "Generate"
7. Copy the token and store securely

### Local SonarQube with Docker

If you have a local SonarQube instance in Docker:

```bash
# Start SonarQube (if not already running)
docker run -d -p 9000:9000 sonarqube:10-community

# Generate a token via the UI
# Then run the reporter
SONAR_TOKEN=your-token docker compose up
```

## API Compatibility

The reporter retrieves data using these SonarQube 26.8.0.126808 API endpoints:

- `/api/system/status` - Version and system information
- `/api/projects/search` - Project information
- `/api/measures/component` - Metrics and measures
- `/api/issues/search` - Detailed issues and bugs
- `/api/hotspots/search` - Security hotspots
- `/api/qualitygates/project_status` - Quality Gate status
- `/api/components/tree` - Files and components
- `/api/rules/search` - Rule definitions

The reporter handles:
- Pagination for large result sets
- Missing or unavailable metrics
- Authentication failures
- Rate limiting
- HTTP errors with helpful messages

## Development

### Building

```bash
make build
```

### Running Tests

```bash
make test
```

### Running with Example Parameters

```bash
make run-example
```

### Code Formatting

```bash
make fmt
```

### Linting

```bash
make lint
```

(Requires `golangci-lint`)

## Project Structure

```
sonar-reporter/
├── cmd/
│   └── sonar-reporter/
│       └── main.go              # CLI entry point
├── internal/
│   ├── sonar/
│   │   └── client.go            # SonarQube API client
│   ├── model/
│   │   └── models.go            # Data models
│   ├── collector/
│   │   └── collector.go         # Data collection orchestration
│   ├── analyzer/
│   │   └── analyzer.go          # Analysis and scoring
│   └── reporter/
│       ├── reporter.go          # Report generation orchestration
│       ├── markdown.go          # Markdown report format
│       ├── json.go              # JSON report format
│       └── html.go              # HTML report format
├── Dockerfile                    # Multi-stage Docker build
├── docker-compose.yml            # Docker Compose configuration
├── Makefile                      # Build automation
├── go.mod                        # Go module definition
└── README.md                     # This file
```

## Examples

### Example 1: Basic Report Generation

```bash
SONAR_TOKEN=my-token ./sonar-reporter \
  --project my-api \
  --format markdown
```

This generates a Markdown report at `./reports/my-api-*.md`.

### Example 2: Full Report Generation with Custom Output

```bash
./sonar-reporter \
  --url http://sonarqube.example.com \
  --project my-api \
  --token my-token \
  --output /var/reports \
  --format markdown,json,html \
  --verbose
```

### Example 3: Docker Execution

```bash
# Create a .env file
echo "SONAR_TOKEN=my-token" > .env

# Run the reporter in Docker
docker compose run --rm -it sonar-reporter
```

Then provide:
- SonarQube URL: `http://host.docker.internal:9000` (Docker Desktop)
- Project key: your project key

## Report Sections

Each generated report includes:

1. **Executive Summary**
   - Overall assessment (HEALTHY, ATTENTION REQUIRED, HIGH RISK, CRITICAL)
   - Assessment reasons
   - Key metrics overview

2. **Metrics Dashboard**
   - Quality Gate status
   - Security, Reliability, Maintainability ratings
   - Coverage, duplication, complexity metrics

3. **Findings Summary**
   - Issues by severity
   - Issues by type

4. **Security Assessment**
   - Security rating
   - Vulnerabilities and hotspots
   - Critical finding alerts

5. **Reliability Assessment**
   - Reliability rating
   - Open bugs

6. **Maintainability Assessment**
   - Maintainability rating
   - Code smells
   - Technical debt

7. **Top Problematic Files**
   - Files with most issues

8. **Most Common Issues**
   - Rules sorted by occurrence and severity

9. **Quality Gate Details**
   - Failed/passed conditions

10. **Detailed Findings**
    - Sample of open issues with full details

## Security Considerations

- **Token Handling**: Never logs or displays tokens
- **Credential Prompts**: Uses secure password input (no echo)
- **Environment Variables**: Supports `SONAR_TOKEN` for non-interactive usage
- **Output Sanitization**: Escapes HTML in all report formats
- **HTTPS Support**: Works with secured SonarQube instances
- **No Hardcoding**: No credentials committed to version control

## Troubleshooting

### Connection Error: "Connection refused"

```
Error: failed to get project: connection refused
```

**Solution**: Verify SonarQube is running and the URL is correct.

```bash
curl http://localhost:9000/api/system/status
```

### Authentication Error: "401 Unauthorized"

```
Error: authentication failed: check token
```

**Solution**: Verify your token is correct and hasn't expired.

1. Generate a new token in SonarQube UI
2. Pass it with the `--token` flag or `SONAR_TOKEN` environment variable

### Access Forbidden: "403 Forbidden"

```
Error: access forbidden: insufficient permissions
```

**Solution**: Ensure your token user has "Browse" permission on the project.

### Project Not Found

```
Error: project not found
```

**Solution**: Verify the project key is correct. List projects via:

```bash
curl -s http://localhost:9000/api/projects/search | jq '.components[].key'
```

## Performance Notes

- Handles projects with thousands of findings efficiently
- Paginated API requests (500 results per page)
- Concurrent data fetching where safe
- Rule metadata caching
- Completes typical reports in 5-30 seconds

## Testing

Unit tests are included for:
- API client functionality
- Pagination handling
- Issue aggregation
- Analysis and scoring
- Report generation

Run tests with:

```bash
make test
```

Or:

```bash
go test -v ./...
```

## Limitations

- Does not modify projects or issues (read-only)
- Does not fetch source code content
- Historical trend data requires API availability
- Some advanced metrics may not be available in all SonarQube editions

## License

[Add your license here]

## Support

For issues, questions, or contributions, please refer to the project repository.

## Changelog

### Version 1.0.0 (Initial Release)

- Complete SonarQube API integration
- Markdown, JSON, and HTML report formats
- Executive summary with risk assessment
- Docker and Docker Compose support
- Comprehensive security and code quality analysis

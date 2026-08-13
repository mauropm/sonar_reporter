# Quick Start Guide

Get up and running with SonarQube Reporter in 5 minutes.

## Prerequisites

- Go 1.21+ (or Docker for containerized usage)
- SonarQube 26.8.0+ running locally or remotely
- A SonarQube authentication token

## Step 1: Get Your SonarQube Token

1. Open SonarQube: `http://localhost:9000`
2. Click your avatar → "My Account" → "Security"
3. Click "Generate Tokens"
4. Create token named "sonar-reporter"
5. Copy the token (you won't see it again)

## Step 2: Build the Application

```bash
cd sonar_reporter
go build -o sonar-reporter ./cmd/sonar-reporter/
```

## Step 3: Run the Reporter (Interactive)

```bash
./sonar-reporter
```

You'll be prompted for:
- SonarQube URL (default: `http://localhost:9000`)
- Project key (e.g., `my-api`)
- Authentication token (hidden input)

## Step 4: Check Your Reports

Reports are generated in `./reports/`:
- `my-api-20260812-150405.md` - Markdown report
- `my-api-20260812-150405.json` - JSON data
- `my-api-20260812-150405.html` - Interactive HTML

Open the HTML report in a browser:
```bash
open ./reports/*.html
```

## Using Environment Variables (Non-Interactive)

If you prefer non-interactive mode:

```bash
export SONAR_URL=http://localhost:9000
export SONAR_TOKEN=your-token-here

./sonar-reporter --project my-api
```

## Using Docker

```bash
docker build -t sonar-reporter:latest .
docker compose run --rm -it sonar-reporter
```

Or with environment variables:
```bash
SONAR_TOKEN=your-token-here docker compose run --rm -it sonar-reporter
```

## Troubleshooting

### "Connection refused"
SonarQube isn't running or the URL is wrong.
```bash
curl http://localhost:9000/api/system/status
```

### "Project not found"
Check your project key:
```bash
curl -s http://localhost:9000/api/projects/search | jq '.components[].key'
```

### "authentication failed"
Generate a new token and try again.

## Next Steps

- Read [EXAMPLES.md](EXAMPLES.md) for more usage patterns
- Read [README.md](README.md) for complete documentation
- See generated HTML report for project details

## Key Features

✓ Executive summary with risk assessment  
✓ Security analysis & vulnerability tracking  
✓ Test coverage metrics  
✓ Code quality ratings  
✓ Technical debt estimation  
✓ Prioritized remediation plan  
✓ Multiple output formats (Markdown, JSON, HTML)  
✓ Docker support  
✓ CI/CD integration ready  

## Support

For detailed usage, configuration, and troubleshooting, see:
- [README.md](README.md) - Complete documentation
- [EXAMPLES.md](EXAMPLES.md) - Usage examples and patterns
- [test-reporter.sh](test-reporter.sh) - Verify your setup

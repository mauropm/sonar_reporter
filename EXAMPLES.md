# SonarQube Reporter - Usage Examples

## Prerequisites

1. A running SonarQube instance (e.g., `http://localhost:9000`)
2. A SonarQube authentication token
3. A project analyzed in SonarQube

## Creating a SonarQube Token

### Step 1: Open SonarQube UI

Navigate to `http://localhost:9000` in your browser.

### Step 2: Access Token Settings

1. Click your avatar in the top-right corner
2. Click "My Account"
3. Click "Security" tab
4. Click "Generate Tokens"

### Step 3: Generate Token

1. Enter a token name (e.g., "sonar-reporter")
2. Select expiration (optional)
3. Click "Generate"
4. **Copy the token immediately** (you won't see it again)

## Example 1: Interactive Mode

The simplest way to get started:

```bash
./sonar-reporter
```

You'll be prompted for:
- SonarQube URL: Press Enter for default `http://localhost:9000`
- Project key: Enter your project key (e.g., `my-api`)
- Token: Enter your token (input is hidden)

Reports will be generated in `./reports/`

## Example 2: Using Environment Variables

Pre-configure your SonarQube URL and token:

```bash
export SONAR_URL=http://localhost:9000
export SONAR_TOKEN=squ_1234567890abcdef1234567890

./sonar-reporter
```

Then when prompted, just enter the project key.

## Example 3: Full Non-Interactive Mode

```bash
./sonar-reporter \
  --url http://localhost:9000 \
  --project my-api \
  --token squ_1234567890abcdef1234567890 \
  --output ./reports \
  --format markdown,json,html
```

## Example 4: Markdown Report Only

If you only want Markdown output:

```bash
./sonar-reporter \
  --url http://localhost:9000 \
  --project my-api \
  --token "$SONAR_TOKEN" \
  --format markdown
```

This generates only the `.md` file, which is good for sharing in documentation.

## Example 5: JSON Report for Integration

Generate JSON for programmatic consumption:

```bash
./sonar-reporter \
  --url http://localhost:9000 \
  --project my-api \
  --token "$SONAR_TOKEN" \
  --format json
```

The JSON report contains all raw data and analysis, suitable for:
- Importing into dashboards
- Automated alerting
- Integration with other tools
- Data analysis

## Example 6: HTML Report for Sharing

Generate a standalone HTML report:

```bash
./sonar-reporter \
  --url http://localhost:9000 \
  --project my-api \
  --token "$SONAR_TOKEN" \
  --format html \
  --output ./public
```

Open the generated HTML file in a browser. It's completely self-contained with no external dependencies.

## Example 7: Verbose Output

See detailed progress information:

```bash
./sonar-reporter \
  --url http://localhost:9000 \
  --project my-api \
  --token "$SONAR_TOKEN" \
  --verbose
```

## Example 8: Using Make

If you have Make installed:

```bash
make run-example
```

Edit the Makefile to customize the parameters.

## Example 9: Docker Execution

### Create a .env file with your token:

```bash
cat > .env << EOF
SONAR_TOKEN=squ_1234567890abcdef1234567890
EOF
```

### Run the reporter in Docker:

```bash
docker compose run --rm -it sonar-reporter
```

This uses the values from `.env` and Docker Compose configuration.

### On Docker Desktop (macOS/Windows):

The Docker image can reach your local SonarQube via:
- `http://host.docker.internal:9000`

### On Linux:

If running Docker on Linux, you may need to use:
- `http://172.17.0.1:9000` (depends on your Docker network)
- Or create a custom Docker network

## Example 10: Remote SonarQube Server

For a remote SonarQube instance:

```bash
./sonar-reporter \
  --url https://sonarqube.example.com \
  --project my-api \
  --token "$SONAR_TOKEN"
```

The reporter automatically uses HTTPS and validates certificates.

## Example 11: Batch Processing Multiple Projects

Create a script to generate reports for multiple projects:

```bash
#!/bin/bash

SONAR_URL="http://localhost:9000"
SONAR_TOKEN="$1"

projects=("api-service" "web-frontend" "mobile-app" "data-pipeline")

for project in "${projects[@]}"; do
  echo "Generating report for $project..."
  ./sonar-reporter \
    --url "$SONAR_URL" \
    --project "$project" \
    --token "$SONAR_TOKEN" \
    --output "./reports/$project" \
    --format markdown,json,html
done

echo "All reports generated!"
```

Usage:
```bash
chmod +x batch-reporter.sh
./batch-reporter.sh squ_1234567890abcdef1234567890
```

## Example 12: Integration with CI/CD

### GitHub Actions

```yaml
name: Generate SonarQube Reports

on:
  schedule:
    - cron: '0 0 * * *'  # Daily at midnight

jobs:
  sonar-report:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'
      
      - name: Build reporter
        run: make build
      
      - name: Generate reports
        env:
          SONAR_URL: https://sonarqube.example.com
          SONAR_TOKEN: ${{ secrets.SONAR_TOKEN }}
        run: |
          ./bin/sonar-reporter \
            --project my-api \
            --output ./reports \
            --format markdown,json,html
      
      - name: Upload artifacts
        uses: actions/upload-artifact@v3
        with:
          name: sonar-reports
          path: reports/
```

### GitLab CI

```yaml
sonar-report:
  image: golang:1.21-alpine
  stage: report
  script:
    - apk add --no-cache git
    - go build -o sonar-reporter ./cmd/sonar-reporter/
    - ./sonar-reporter \
        --url $SONAR_URL \
        --project $CI_PROJECT_NAME \
        --token $SONAR_TOKEN \
        --output ./reports \
        --format markdown,json,html
  artifacts:
    paths:
      - reports/
    expire_in: 30 days
  only:
    - schedules
```

## Troubleshooting Examples

### Connection Issue

Problem: `Error: Connection refused`

Solution:
```bash
# Verify SonarQube is running
curl http://localhost:9000/api/system/status

# Check firewall/network
ping localhost
```

### Authentication Issue

Problem: `Error: authentication failed: check token`

Solution:
```bash
# Generate a new token in SonarQube UI
# Verify token is correct
echo $SONAR_TOKEN

# Try again with explicit token
./sonar-reporter \
  --url http://localhost:9000 \
  --project my-api \
  --token "YOUR_NEW_TOKEN"
```

### Project Not Found

Problem: `Error: project not found`

Solution:
```bash
# List all available projects
curl -s http://localhost:9000/api/projects/search \
  -u "YOUR_TOKEN:" | jq '.components[].key'

# Use one of the listed project keys
./sonar-reporter --project <valid-project-key>
```

### Permission Denied

Problem: `Error: access forbidden: insufficient permissions`

Solution:
1. Ensure your user has "Browse" permission on the project
2. In SonarQube: Administration → Projects → select project → Users
3. Add your user with "Browse" permission

## Report Output Examples

After running the reporter, you'll see output like:

```
Connecting to SonarQube... ✓ (v26.8.0.126808)
Loading project... ✓
Collecting analysis data... ✓
Analyzing findings... ✓
✓ Generated: ./reports/my-api-20260812-150405.md
✓ Generated: ./reports/my-api-20260812-150405.json
✓ Generated: ./reports/my-api-20260812-150405.html

Reports generated in: ./reports
```

The reports are ready to:
- **Markdown**: Include in documentation, email, or git commits
- **JSON**: Parse programmatically
- **HTML**: Open in browser, share with stakeholders

## Advanced Workflows

### Generate Weekly Reports and Archive

```bash
#!/bin/bash
mkdir -p archive/$(date +%Y-%m)

./sonar-reporter \
  --project my-api \
  --token "$SONAR_TOKEN" \
  --output ./reports \
  --format markdown,json,html

# Archive this week's report
cp reports/* "archive/$(date +%Y-%m)/week-$(date +%W)/" 2>/dev/null || true
```

### Generate Reports with Timestamp Comparison

```bash
current_dir="reports/$(date +%Y-%m-%d)"
mkdir -p "$current_dir"

./sonar-reporter \
  --project my-api \
  --token "$SONAR_TOKEN" \
  --output "$current_dir" \
  --format json

# Compare with previous day's report
if [ -d "reports/$(date -v-1d +%Y-%m-%d)" ]; then
  echo "New issues since yesterday:"
  # Parse JSON to find new issues
fi
```

## Monitoring and Alerting

### Alert on Critical Issues

```bash
#!/bin/bash

./sonar-reporter \
  --project my-api \
  --token "$SONAR_TOKEN" \
  --output /tmp \
  --format json

critical=$(jq '.analysis.criticalFindings' /tmp/my-api-*.json)

if [ "$critical" -gt 0 ]; then
  # Send alert
  curl -X POST https://alerts.example.com \
    -d "{\"project\": \"my-api\", \"critical_issues\": $critical}"
fi
```

## Performance Tips

1. **First Run**: Initial runs may take 30-60 seconds as the reporter fetches all data
2. **Subsequent Runs**: Cached data makes subsequent runs faster
3. **Large Projects**: Projects with 10k+ issues may take 1-2 minutes
4. **Network**: On high-latency networks, increase API timeout via code modification

## Security Notes

- **Never commit `.env` files** with real tokens
- **Use `SONAR_TOKEN` environment variable** for CI/CD
- **Rotate tokens regularly** in SonarQube
- **Restrict report access** if they contain sensitive information
- **Use HTTPS** for remote SonarQube servers

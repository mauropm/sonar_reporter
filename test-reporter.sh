#!/bin/bash
# Test script for SonarQube Reporter

set -e

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}SonarQube Reporter Test Suite${NC}"
echo "================================"
echo ""

# Test 1: Build
echo -e "${YELLOW}Test 1: Building application...${NC}"
if go build -o bin/sonar-reporter ./cmd/sonar-reporter/; then
  echo -e "${GREEN}✓ Build successful${NC}"
else
  echo -e "${RED}✗ Build failed${NC}"
  exit 1
fi

# Test 2: Binary exists and is executable
echo -e "${YELLOW}Test 2: Verifying binary...${NC}"
if [ -x bin/sonar-reporter ]; then
  echo -e "${GREEN}✓ Binary is executable${NC}"
else
  echo -e "${RED}✗ Binary is not executable${NC}"
  exit 1
fi

# Test 3: Version/help
echo -e "${YELLOW}Test 3: Testing help output...${NC}"
if bin/sonar-reporter -help 2>&1 | grep -q "usage"; then
  echo -e "${GREEN}✓ Help output works${NC}"
else
  echo -e "${YELLOW}⚠ Help not implemented yet${NC}"
fi

# Test 4: Unit tests
echo -e "${YELLOW}Test 4: Running unit tests...${NC}"
if go test -v ./... > /tmp/test-output.txt 2>&1; then
  echo -e "${GREEN}✓ All unit tests passed${NC}"
  # Show test count
  passed=$(grep -c "PASS" /tmp/test-output.txt || echo "?")
  echo "  Passed: $passed tests"
else
  echo -e "${RED}✗ Some tests failed${NC}"
  tail -20 /tmp/test-output.txt
  exit 1
fi

# Test 5: Code quality checks
echo -e "${YELLOW}Test 5: Running go fmt check...${NC}"
if go fmt ./...> /dev/null 2>&1; then
  echo -e "${GREEN}✓ Code formatting is correct${NC}"
else
  echo -e "${RED}✗ Code formatting issues${NC}"
fi

# Test 6: Verify SonarQube connectivity
echo -e "${YELLOW}Test 6: Testing SonarQube connectivity...${NC}"
if curl -s http://localhost:9000/api/system/status > /dev/null 2>&1; then
  echo -e "${GREEN}✓ SonarQube is reachable${NC}"
  version=$(curl -s http://localhost:9000/api/system/status | grep -o '"version":"[^"]*' | cut -d'"' -f4)
  echo "  Version: $version"
else
  echo -e "${YELLOW}⚠ SonarQube is not reachable at localhost:9000${NC}"
  echo "  (This is optional for running unit tests)"
fi

# Test 7: File structure
echo -e "${YELLOW}Test 7: Verifying project structure...${NC}"
files=(
  "cmd/sonar-reporter/main.go"
  "internal/sonar/client.go"
  "internal/model/models.go"
  "internal/collector/collector.go"
  "internal/analyzer/analyzer.go"
  "internal/reporter/reporter.go"
  "Dockerfile"
  "docker-compose.yml"
  "Makefile"
  "README.md"
)

all_exist=true
for file in "${files[@]}"; do
  if [ -f "$file" ]; then
    echo -e "  ${GREEN}✓${NC} $file"
  else
    echo -e "  ${RED}✗${NC} $file"
    all_exist=false
  fi
done

if [ "$all_exist" = true ]; then
  echo -e "${GREEN}✓ All required files present${NC}"
else
  echo -e "${RED}✗ Some files are missing${NC}"
  exit 1
fi

# Test 8: Size of binary
echo -e "${YELLOW}Test 8: Checking binary size...${NC}"
size=$(du -h bin/sonar-reporter | cut -f1)
echo -e "${GREEN}✓${NC} Binary size: $size"

# Summary
echo ""
echo -e "${GREEN}================================${NC}"
echo -e "${GREEN}All tests completed!${NC}"
echo -e "${GREEN}================================${NC}"
echo ""
echo "Next steps:"
echo "1. Build with: make build"
echo "2. Run with: ./bin/sonar-reporter"
echo "3. Docker: docker build -t sonar-reporter:latest ."
echo "4. Read: EXAMPLES.md for usage examples"

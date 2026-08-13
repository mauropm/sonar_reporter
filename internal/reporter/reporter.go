package reporter

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/clarify/sonar-reporter/internal/analyzer"
	"github.com/clarify/sonar-reporter/internal/model"
)

// GenerateReport generates a report in the specified format
func GenerateReport(format, outputDir string, data *model.ProjectData, analysis *analyzer.Analysis) string {
	timestamp := time.Now().Format("20060102-150405")
	projectKey := data.Project.Key

	switch format {
	case "markdown", "md":
		filename := fmt.Sprintf("%s-%s.md", projectKey, timestamp)
		filepath := filepath.Join(outputDir, filename)
		content := generateMarkdownReport(data, analysis)
		if err := os.WriteFile(filepath, []byte(content), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to write markdown report: %v\n", err)
			return ""
		}
		return filepath

	case "json":
		filename := fmt.Sprintf("%s-%s.json", projectKey, timestamp)
		filepath := filepath.Join(outputDir, filename)
		content := generateJSONReport(data, analysis)
		if err := os.WriteFile(filepath, []byte(content), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to write JSON report: %v\n", err)
			return ""
		}
		return filepath

	case "html":
		filename := fmt.Sprintf("%s-%s.html", projectKey, timestamp)
		filepath := filepath.Join(outputDir, filename)
		content := generateHTMLReport(data, analysis)
		if err := os.WriteFile(filepath, []byte(content), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to write HTML report: %v\n", err)
			return ""
		}
		return filepath

	case "pdf":
		filename := fmt.Sprintf("%s-%s.pdf", projectKey, timestamp)
		filePath := filepath.Join(outputDir, filename)
		if err := generatePDFReportFile(filePath, data, analysis); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to write PDF report: %v\n", err)
			return ""
		}
		return filePath

	default:
		return ""
	}
}

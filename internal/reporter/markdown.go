package reporter

import (
	"fmt"
	"strings"
	"time"

	"github.com/clarify/sonar-reporter/internal/analyzer"
	"github.com/clarify/sonar-reporter/internal/model"
)

func generateMarkdownReport(data *model.ProjectData, analysis *analyzer.Analysis) string {
	var sb strings.Builder

	// Header
	sb.WriteString("# SonarQube Analysis Report\n\n")
	sb.WriteString(fmt.Sprintf("**Project:** %s  \n", data.Project.Name))
	sb.WriteString(fmt.Sprintf("**Project Key:** %s  \n", data.Project.Key))
	sb.WriteString(fmt.Sprintf("**Analysis Date:** %s  \n", time.Now().Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("**SonarQube Version:** 26.8.0.126808  \n\n"))

	// Executive Summary
	sb.WriteString("## Executive Summary\n\n")

	sb.WriteString(fmt.Sprintf("**Quality Gate:** `%s`\n\n", qgStatus(data.QualityGate)))

	// Ratings
	sb.WriteString("**Quality Ratings:**\n")
	sb.WriteString(fmt.Sprintf("- Security: %s\n", analysis.SecurityRating))
	sb.WriteString(fmt.Sprintf("- Reliability: %s\n", analysis.ReliabilityRating))
	sb.WriteString(fmt.Sprintf("- Maintainability: %s\n\n", analysis.MaintainabilityRating))

	// Key metrics
	sb.WriteString("**Key Metrics:**\n")
	sb.WriteString(fmt.Sprintf("- Total Issues: %d\n", analysis.BlockerFindings+analysis.CriticalFindings+analysis.HighFindings+analysis.MediumFindings+analysis.LowFindings))
	sb.WriteString(fmt.Sprintf("- Blocker: %d | Critical: %d | High: %d | Medium: %d | Low: %d\n", analysis.BlockerFindings, analysis.CriticalFindings, analysis.HighFindings, analysis.MediumFindings, analysis.LowFindings))
	sb.WriteString(fmt.Sprintf("- Test Coverage: %.1f%%\n", analysis.CoverageValue))
	sb.WriteString(fmt.Sprintf("- Code Duplication: %.1f%%\n", analysis.DuplicationValue))
	sb.WriteString(fmt.Sprintf("- Technical Debt: %.0f minutes\n", analysis.TechnicalDebtValue))
	sb.WriteString(fmt.Sprintf("- Security Hotspots: %d\n\n", data.IssueStats.SecurityHotspots))

	// Top risks
	if len(analysis.TopRisks) > 0 {
		sb.WriteString("**Main Risks:**\n")
		for _, risk := range analysis.TopRisks {
			sb.WriteString(fmt.Sprintf("- %s\n", risk))
		}
		sb.WriteString("\n")
	}

	// Recommendations
	if len(analysis.RecommendedActions) > 0 {
		sb.WriteString("**Recommended Actions:**\n")
		for _, action := range analysis.RecommendedActions {
			sb.WriteString(fmt.Sprintf("- %s\n", action))
		}
		sb.WriteString("\n")
	}

	// Metrics Dashboard
	sb.WriteString("## Metrics Dashboard\n\n")
	sb.WriteString(fmt.Sprintf("| Metric | Value |\n"))
	sb.WriteString(fmt.Sprintf("|--------|-------|\n"))
	sb.WriteString(fmt.Sprintf("| Quality Gate | %s |\n", qgStatus(data.QualityGate)))
	sb.WriteString(fmt.Sprintf("| Lines of Code | %.0f |\n", getMeasure(data, "lines")))
	sb.WriteString(fmt.Sprintf("| Files | %.0f |\n", getMeasure(data, "files")))
	sb.WriteString(fmt.Sprintf("| Functions | %.0f |\n", getMeasure(data, "functions")))
	sb.WriteString(fmt.Sprintf("| Test Coverage | %.1f%% |\n", analysis.CoverageValue))
	sb.WriteString(fmt.Sprintf("| Code Duplication | %.1f%% |\n", analysis.DuplicationValue))
	sb.WriteString(fmt.Sprintf("| Complexity (Cyclomatic) | %.0f |\n", getMeasure(data, "complexity")))
	sb.WriteString(fmt.Sprintf("| Cognitive Complexity | %.0f |\n", getMeasure(data, "cognitive_complexity")))
	sb.WriteString(fmt.Sprintf("| Technical Debt | %.0f minutes |\n\n", analysis.TechnicalDebtValue))

	// Findings Summary
	sb.WriteString("## Findings Summary\n\n")
	sb.WriteString(fmt.Sprintf("| Severity | Count | Percentage |\n"))
	sb.WriteString(fmt.Sprintf("|----------|-------|------------|\n"))

	totalIssues := analysis.BlockerFindings + analysis.CriticalFindings + analysis.HighFindings + analysis.MediumFindings + analysis.LowFindings
	if totalIssues > 0 {
		sb.WriteString(fmt.Sprintf("| BLOCKER | %d | %.1f%% |\n", analysis.BlockerFindings, float64(analysis.BlockerFindings)*100/float64(totalIssues)))
		sb.WriteString(fmt.Sprintf("| CRITICAL | %d | %.1f%% |\n", analysis.CriticalFindings, float64(analysis.CriticalFindings)*100/float64(totalIssues)))
		sb.WriteString(fmt.Sprintf("| HIGH | %d | %.1f%% |\n", analysis.HighFindings, float64(analysis.HighFindings)*100/float64(totalIssues)))
		sb.WriteString(fmt.Sprintf("| MEDIUM | %d | %.1f%% |\n", analysis.MediumFindings, float64(analysis.MediumFindings)*100/float64(totalIssues)))
		sb.WriteString(fmt.Sprintf("| LOW | %d | %.1f%% |\n", analysis.LowFindings, float64(analysis.LowFindings)*100/float64(totalIssues)))
	}
	sb.WriteString("\n")

	// Issues by type
	sb.WriteString("## Issues by Type\n\n")
	sb.WriteString(fmt.Sprintf("| Type | Count |\n"))
	sb.WriteString(fmt.Sprintf("|------|-------|\n"))
	for issueType, count := range analysis.FindingsByType {
		sb.WriteString(fmt.Sprintf("| %s | %d |\n", issueType, count))
	}
	sb.WriteString("\n")

	// Security section
	sb.WriteString("## Security Assessment\n\n")
	sb.WriteString(fmt.Sprintf("**Security Rating:** %s\n\n", analysis.SecurityRating))
	sb.WriteString(fmt.Sprintf("**Vulnerabilities:** %d\n", analysis.OpenVulnerabilities))
	sb.WriteString(fmt.Sprintf("**Security Hotspots:** %d\n\n", data.IssueStats.SecurityHotspots))

	if data.IssueStats.BySeverity["CRITICAL"] > 0 {
		sb.WriteString(fmt.Sprintf("⚠️ **Critical vulnerabilities detected:** %d\n\n", data.IssueStats.BySeverity["CRITICAL"]))
	}

	// Reliability section
	sb.WriteString("## Reliability Assessment\n\n")
	sb.WriteString(fmt.Sprintf("**Reliability Rating:** %s\n\n", analysis.ReliabilityRating))
	sb.WriteString(fmt.Sprintf("**Open Bugs:** %d\n\n", analysis.OpenBugs))

	// Maintainability section
	sb.WriteString("## Maintainability Assessment\n\n")
	sb.WriteString(fmt.Sprintf("**Maintainability Rating:** %s\n\n", analysis.MaintainabilityRating))
	sb.WriteString(fmt.Sprintf("**Code Smells:** %d\n", analysis.OpenCodeSmells))
	sb.WriteString(fmt.Sprintf("**Technical Debt:** %.0f minutes\n", analysis.TechnicalDebtValue))
	sb.WriteString(fmt.Sprintf("**Code Duplication:** %.1f%%\n\n", analysis.DuplicationValue))

	// Top problematic files
	sb.WriteString("## Top Problematic Files\n\n")
	components := analyzer.GetComponentsByRisk(analysis)
	if len(components) > 0 {
		sb.WriteString(fmt.Sprintf("| File | Issues |\n"))
		sb.WriteString(fmt.Sprintf("|------|--------|\n"))
		for i, comp := range components {
			if i >= 10 {
				break
			}
			sb.WriteString(fmt.Sprintf("| %s | %d |\n", comp.Name, comp.IssueCount))
		}
		sb.WriteString("\n")
	}

	// Top problematic rules
	sb.WriteString("## Most Common Issues (Rules)\n\n")
	rules := analyzer.GetRulesByOccurrence(analysis)
	if len(rules) > 0 {
		sb.WriteString(fmt.Sprintf("| Rule | Severity | Occurrences | Files |\n"))
		sb.WriteString(fmt.Sprintf("|------|----------|-------------|-------|\n"))
		for i, rule := range rules {
			if i >= 15 {
				break
			}
			numFiles := len(rule.AffectedComponents)
			sb.WriteString(fmt.Sprintf("| %s | %s | %d | %d |\n", rule.Name, rule.Severity, rule.Occurrences, numFiles))
		}
		sb.WriteString("\n")
	}

	// Quality Gate Details
	if data.QualityGate != nil && len(data.QualityGate.Conditions) > 0 {
		sb.WriteString("## Quality Gate Details\n\n")
		sb.WriteString(fmt.Sprintf("**Status:** %s\n\n", data.QualityGate.Status))
		sb.WriteString(fmt.Sprintf("| Metric | Operator | Threshold | Actual | Status |\n"))
		sb.WriteString(fmt.Sprintf("|--------|----------|-----------|--------|--------|\n"))
		for _, cond := range data.QualityGate.Conditions {
			status := "✓"
			if cond.Status != "OK" {
				status = "✗"
			}
			sb.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s |\n", cond.Metric, cond.Operator, cond.Value, cond.Actual, status))
		}
		sb.WriteString("\n")
	}

	// Detailed Issues
	sb.WriteString("## Detailed Findings\n\n")

	// Group by severity
	severities := []string{"BLOCKER", "CRITICAL", "HIGH", "MEDIUM", "LOW"}
	for _, severity := range severities {
		var issues []model.Issue
		for _, issue := range data.Issues {
			if issue.Severity == severity && (issue.Status != "CLOSED" && issue.Status != "RESOLVED") {
				issues = append(issues, issue)
			}
		}

		if len(issues) == 0 {
			continue
		}

		sb.WriteString(fmt.Sprintf("### %s (%d)\n\n", severity, len(issues)))

		// Show all issues
		for _, issue := range issues {
			rule := data.Rules[issue.RuleKey]
			ruleName := rule.Name
			if ruleName == "" {
				ruleName = issue.RuleKey
			}
			sb.WriteString(fmt.Sprintf("**%s** | %s | %s\n\n", issue.Key, issue.Type, issue.Status))
			sb.WriteString(fmt.Sprintf("- **Message:** %s\n", issue.Message))
			sb.WriteString(fmt.Sprintf("- **File:** %s\n", issue.Component))
			if issue.Line > 0 {
				sb.WriteString(fmt.Sprintf("- **Line:** %d\n", issue.Line))
			}
			sb.WriteString(fmt.Sprintf("- **Rule:** %s\n", ruleName))
			if issue.Effort != "" {
				sb.WriteString(fmt.Sprintf("- **Effort:** %s\n", issue.Effort))
			}
			sb.WriteString("\n")
		}
	}

	// Footer
	sb.WriteString("---\n\n")
	sb.WriteString(fmt.Sprintf("*Report generated on %s by SonarQube Reporter*\n", time.Now().Format("2006-01-02 15:04:05")))

	return sb.String()
}

func qgStatus(qg *model.QualityGate) string {
	if qg == nil {
		return "UNKNOWN"
	}
	if qg.Status == "ERROR" {
		return "FAILED"
	}
	return "PASSED"
}

func getMeasure(data *model.ProjectData, key string) float64 {
	if val, ok := data.Measures[key]; ok {
		return val
	}
	return 0
}

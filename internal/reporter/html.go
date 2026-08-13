package reporter

import (
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/clarify/sonar-reporter/internal/analyzer"
	"github.com/clarify/sonar-reporter/internal/model"
)

func generateHTMLReport(data *model.ProjectData, analysis *analyzer.Analysis) string {
	var sb strings.Builder

	// HTML header
	sb.WriteString(`<!DOCTYPE html>
<html lang="en">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>SonarQube Analysis Report - `)
	sb.WriteString(html.EscapeString(data.Project.Name))
	sb.WriteString(`</title>
	<style>
		* { margin: 0; padding: 0; box-sizing: border-box; }
		body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif; line-height: 1.6; color: #333; background: #f5f5f5; }
		.container { max-width: 1200px; margin: 0 auto; padding: 20px; background: white; }
		header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 40px; margin: -20px -20px 30px -20px; }
		header h1 { font-size: 2.5em; margin-bottom: 10px; }
		header .meta { font-size: 0.95em; opacity: 0.9; }
		.dashboard { display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 20px; margin: 30px 0; }
		.metric-card { background: #f9f9f9; border: 1px solid #ddd; padding: 20px; border-radius: 8px; }
		.metric-card .label { font-size: 0.9em; color: #666; text-transform: uppercase; letter-spacing: 1px; }
		.metric-card .value { font-size: 2em; font-weight: bold; color: #667eea; margin-top: 10px; }
		.metric-card.critical .value { color: #dc3545; }
		.metric-card.high .value { color: #ff6b6b; }
		.metric-card.medium .value { color: #ffc107; }
		.metric-card.success .value { color: #28a745; }
		table { width: 100%; border-collapse: collapse; margin: 20px 0; }
		table th { background: #f5f5f5; padding: 12px; text-align: left; font-weight: 600; border-bottom: 2px solid #ddd; }
		table td { padding: 10px 12px; border-bottom: 1px solid #eee; }
		table tr:hover { background: #f9f9f9; }
		.severity-blocker { background: #dc3545; color: white; padding: 2px 8px; border-radius: 3px; font-size: 0.85em; font-weight: bold; }
		.severity-critical { background: #fd7e14; color: white; padding: 2px 8px; border-radius: 3px; font-size: 0.85em; font-weight: bold; }
		.severity-high { background: #ff6b6b; color: white; padding: 2px 8px; border-radius: 3px; font-size: 0.85em; font-weight: bold; }
		.severity-medium { background: #ffc107; color: white; padding: 2px 8px; border-radius: 3px; font-size: 0.85em; font-weight: bold; }
		.severity-low { background: #6c757d; color: white; padding: 2px 8px; border-radius: 3px; font-size: 0.85em; font-weight: bold; }
		h2 { border-bottom: 2px solid #667eea; padding-bottom: 10px; margin-top: 40px; margin-bottom: 20px; }
		h3 { margin-top: 25px; margin-bottom: 15px; color: #667eea; }
		.issue { background: #f9f9f9; border-left: 4px solid #ff6b6b; padding: 15px; margin: 15px 0; border-radius: 4px; }
		.issue.resolved { border-left-color: #28a745; opacity: 0.7; }
		.issue-key { font-weight: bold; font-family: monospace; color: #667eea; }
		.issue-message { margin: 10px 0; }
		.issue-details { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 10px; margin-top: 10px; font-size: 0.9em; }
		.issue-detail-item { color: #666; }
		.issue-detail-label { font-weight: 600; color: #333; }
		footer { border-top: 1px solid #ddd; margin-top: 50px; padding-top: 20px; text-align: center; color: #999; font-size: 0.9em; }
		.bar-chart { margin: 20px 0; }
		.bar-item { display: flex; align-items: center; margin: 10px 0; }
		.bar-label { width: 100px; font-size: 0.9em; }
		.bar-fill { background: linear-gradient(90deg, #667eea, #764ba2); height: 25px; border-radius: 3px; display: flex; align-items: center; padding: 0 10px; color: white; font-weight: bold; }
		.bar-value { margin-left: 10px; min-width: 50px; }
		.risk-list { list-style: none; padding: 0; }
		.risk-list li { padding: 10px; margin: 5px 0; background: #f9f9f9; border-left: 3px solid #ffc107; }
		.risk-list li strong { color: #ff6b6b; }
	</style>
</head>
<body>
	<div class="container">
`)

	// Header
	sb.WriteString(`		<header>
			<h1>SonarQube Analysis Report</h1>
			<div class="meta">`)
	sb.WriteString(html.EscapeString(data.Project.Name))
	sb.WriteString(` (`)
	sb.WriteString(html.EscapeString(data.Project.Key))
	sb.WriteString(`) • Generated `)
	sb.WriteString(time.Now().Format("2006-01-02 15:04:05"))
	sb.WriteString(`</div>
		</header>
`)


	// Dashboard
	sb.WriteString(`		<h2>Quality Metrics Dashboard</h2>
		<div class="dashboard">
`)

	// Quality Gate
	qgVal := "PASSED"
	qgColor := "success"
	if data.QualityGate != nil && data.QualityGate.Status == "ERROR" {
		qgVal = "FAILED"
		qgColor = "critical"
	}
	sb.WriteString(fmt.Sprintf(`			<div class="metric-card %s">
				<div class="label">Quality Gate</div>
				<div class="value">%s</div>
			</div>
`, qgColor, qgVal))

	// Security Rating
	sb.WriteString(fmt.Sprintf(`			<div class="metric-card">
				<div class="label">Security Rating</div>
				<div class="value">%s</div>
			</div>
`, analysis.SecurityRating))

	// Reliability Rating
	sb.WriteString(fmt.Sprintf(`			<div class="metric-card">
				<div class="label">Reliability Rating</div>
				<div class="value">%s</div>
			</div>
`, analysis.ReliabilityRating))

	// Maintainability Rating
	sb.WriteString(fmt.Sprintf(`			<div class="metric-card">
				<div class="label">Maintainability Rating</div>
				<div class="value">%s</div>
			</div>
`, analysis.MaintainabilityRating))

	// Coverage
	coverageColor := "success"
	if analysis.CoverageValue < 50 {
		coverageColor = "critical"
	} else if analysis.CoverageValue < 80 {
		coverageColor = "high"
	}
	sb.WriteString(fmt.Sprintf(`			<div class="metric-card %s">
				<div class="label">Test Coverage</div>
				<div class="value">%.1f%%</div>
			</div>
`, coverageColor, analysis.CoverageValue))

	// Duplication
	dupColor := "success"
	if analysis.DuplicationValue > 10 {
		dupColor = "critical"
	} else if analysis.DuplicationValue > 5 {
		dupColor = "high"
	}
	sb.WriteString(fmt.Sprintf(`			<div class="metric-card %s">
				<div class="label">Code Duplication</div>
				<div class="value">%.1f%%</div>
			</div>
`, dupColor, analysis.DuplicationValue))

	// Issues count
	totalIssues := analysis.BlockerFindings + analysis.CriticalFindings + analysis.HighFindings + analysis.MediumFindings + analysis.LowFindings
	issueColor := "success"
	if totalIssues > 50 {
		issueColor = "critical"
	} else if totalIssues > 20 {
		issueColor = "high"
	}
	sb.WriteString(fmt.Sprintf(`			<div class="metric-card %s">
				<div class="label">Total Issues</div>
				<div class="value">%d</div>
			</div>
		</div>
`, issueColor, totalIssues))

	// Severity breakdown
	sb.WriteString(`		<h2>Severity Distribution</h2>
		<div class="bar-chart">
`)

	severities := []struct {
		name  string
		count int
	}{
		{"BLOCKER", analysis.BlockerFindings},
		{"CRITICAL", analysis.CriticalFindings},
		{"HIGH", analysis.HighFindings},
		{"MEDIUM", analysis.MediumFindings},
		{"LOW", analysis.LowFindings},
	}

	maxCount := 0
	totalCount := 0
	for _, s := range severities {
		totalCount += s.count
		if s.count > maxCount {
			maxCount = s.count
		}
	}

	for _, s := range severities {
		barWidth := 0.0
		percentage := 0.0
		if maxCount > 0 {
			barWidth = float64(s.count) / float64(maxCount) * 100
		}
		if totalCount > 0 {
			percentage = float64(s.count) / float64(totalCount) * 100
		}
		sb.WriteString(fmt.Sprintf(`			<div class="bar-item">
				<div class="bar-label">%s</div>
				<div class="bar-fill" style="width: %d%%">%d</div>
				<div class="bar-value">%.1f%%</div>
			</div>
`, s.name, int(barWidth), s.count, percentage))
	}
	sb.WriteString(`		</div>
`)

	// Top risks
	if len(analysis.TopRisks) > 0 {
		sb.WriteString(`		<h2>Main Risks</h2>
		<ul class="risk-list">
`)
		for _, risk := range analysis.TopRisks {
			sb.WriteString(fmt.Sprintf(`			<li><strong>%s</strong></li>
`, html.EscapeString(risk)))
		}
		sb.WriteString(`		</ul>
`)
	}

	// Recommended actions
	if len(analysis.RecommendedActions) > 0 {
		sb.WriteString(`		<h2>Recommended Actions</h2>
		<ol>
`)
		for _, action := range analysis.RecommendedActions {
			sb.WriteString(fmt.Sprintf(`			<li>%s</li>
`, html.EscapeString(action)))
		}
		sb.WriteString(`		</ol>
`)
	}

	// Top problematic files
	components := analyzer.GetComponentsByRisk(analysis)
	if len(components) > 0 {
		sb.WriteString(`		<h2>Top Problematic Files</h2>
		<table>
			<thead>
				<tr>
					<th>File</th>
					<th>Issues</th>
				</tr>
			</thead>
			<tbody>
`)
		for i, comp := range components {
			if i >= 15 {
				break
			}
			sb.WriteString(fmt.Sprintf(`				<tr>
					<td>%s</td>
					<td>%d</td>
				</tr>
`, html.EscapeString(comp.Name), comp.IssueCount))
		}
		sb.WriteString(`			</tbody>
		</table>
`)
	}

	// Most common rules
	sb.WriteString(`		<h2>Most Common Issues (Rules)</h2>
		<table>
			<thead>
				<tr>
					<th>Rule</th>
					<th>Severity</th>
					<th>Occurrences</th>
					<th>Affected Files</th>
				</tr>
			</thead>
			<tbody>
`)

	rules := analyzer.GetRulesByOccurrence(analysis)
	for i, rule := range rules {
		if i >= 20 {
			break
		}
		sevClass := fmt.Sprintf("severity-%s", strings.ToLower(rule.Severity))
		sb.WriteString(fmt.Sprintf(`				<tr>
					<td>%s</td>
					<td><span class="%s">%s</span></td>
					<td>%d</td>
					<td>%d</td>
				</tr>
`, html.EscapeString(rule.Name), sevClass, rule.Severity, rule.Occurrences, len(rule.AffectedComponents)))
	}
	sb.WriteString(`			</tbody>
		</table>
`)

	// Detailed issues (top N)
	sb.WriteString(`		<h2>Detailed Findings</h2>
`)

	// Sort issues by severity
	severityOrder := []string{"BLOCKER", "CRITICAL", "HIGH", "MEDIUM", "LOW"}
	for _, severity := range severityOrder {
		for _, issue := range data.Issues {
			if issue.Status == "CLOSED" || issue.Status == "RESOLVED" {
				continue
			}
			if issue.Severity != severity {
				continue
			}

			rule := data.Rules[issue.RuleKey]
			ruleName := rule.Name
			if ruleName == "" {
				ruleName = issue.RuleKey
			}
			sevClass := fmt.Sprintf("severity-%s", strings.ToLower(issue.Severity))

			sb.WriteString(`		<div class="issue">
`)
			sb.WriteString(fmt.Sprintf(`			<div><span class="%s">%s</span> <span class="issue-key">%s</span></div>
`, sevClass, issue.Severity, html.EscapeString(issue.Key)))
			sb.WriteString(fmt.Sprintf(`			<div class="issue-message">%s</div>
`, html.EscapeString(issue.Message)))
			sb.WriteString(`			<div class="issue-details">
`)
			sb.WriteString(fmt.Sprintf(`				<div class="issue-detail-item"><span class="issue-detail-label">File:</span> %s</div>
`, html.EscapeString(issue.Component)))
			if issue.Line > 0 {
				sb.WriteString(fmt.Sprintf(`				<div class="issue-detail-item"><span class="issue-detail-label">Line:</span> %d</div>
`, issue.Line))
			}
			sb.WriteString(fmt.Sprintf(`				<div class="issue-detail-item"><span class="issue-detail-label">Rule:</span> %s</div>
`, html.EscapeString(ruleName)))
			if issue.Effort != "" {
				sb.WriteString(fmt.Sprintf(`				<div class="issue-detail-item"><span class="issue-detail-label">Effort:</span> %s</div>
`, html.EscapeString(issue.Effort)))
			}
			sb.WriteString(`			</div>
			</div>
`)
		}
	}

	// Footer
	sb.WriteString(`		<footer>
`)
	sb.WriteString(fmt.Sprintf(`			<p>Report generated on %s by SonarQube Reporter</p>
`, time.Now().Format("2006-01-02 15:04:05")))
	sb.WriteString(`			<p>SonarQube Version: 26.8.0.126808</p>
		</footer>
	</div>
</body>
</html>
`)

	return sb.String()
}

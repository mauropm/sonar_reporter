package collector

import (
	"context"
	"fmt"

	"github.com/clarify/sonar-reporter/internal/model"
	"github.com/clarify/sonar-reporter/internal/sonar"
)

// CollectProjectData gathers all available data for a project
func CollectProjectData(ctx context.Context, client *sonar.Client, projectKey string) (*model.ProjectData, error) {
	data := &model.ProjectData{
		Measures:         make(map[string]float64),
		Issues:           []model.Issue{},
		Rules:            make(map[string]model.Rule),
		Components:       make(map[string]model.Component),
		SecurityHotspots: []model.SecurityHotspot{},
	}

	// Get project
	project, err := client.GetProject(ctx, projectKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	data.Project = project

	// Get all available metrics
	allMetrics := []string{
		"lines", "ncloc", "files", "directories", "classes", "functions", "methods",
		"statements", "bugs", "new_bugs", "reliability_rating", "vulnerabilities",
		"new_vulnerabilities", "security_rating", "code_smells", "new_code_smells",
		"sqale_rating", "sqale_index", "coverage", "new_coverage", "line_coverage",
		"branch_coverage", "tests", "test_success_density", "duplicated_lines",
		"duplicated_lines_density", "duplicated_blocks", "duplicated_files",
		"complexity", "cognitive_complexity", "comment_lines", "comment_lines_density",
		"comment_lines_percentage", "public_documented_api_density", "technical_debt",
		"technical_debt_ratio", "development_cost", "security_hotspots",
		"security_hotspots_reviewed", "security_review_rating", "alert_status",
		"quality_gate_details",
	}

	// Get measures
	measures, err := client.GetMeasures(ctx, projectKey, allMetrics)
	if err == nil {
		for k, v := range measures {
			data.Measures[k] = parseFloat(v)
		}
	}

	// Get all issues
	issues, err := client.GetIssues(ctx, projectKey, map[string]string{})
	if err != nil {
		return nil, fmt.Errorf("failed to get issues: %w", err)
	}
	data.Issues = issues

	// Collect rules from issues
	ruleKeys := make(map[string]bool)
	for _, issue := range issues {
		if issue.RuleKey != "" {
			ruleKeys[issue.RuleKey] = true
		}
	}
	ruleKeySlice := make([]string, 0, len(ruleKeys))
	for k := range ruleKeys {
		ruleKeySlice = append(ruleKeySlice, k)
	}

	if len(ruleKeySlice) > 0 {
		rules, err := client.GetRules(ctx, ruleKeySlice)
		if err == nil {
			data.Rules = rules
		}
	}

	// Get quality gate
	qg, err := client.GetQualityGate(ctx, projectKey)
	if err == nil {
		data.QualityGate = qg
	}

	// Get components
	components, err := client.GetComponents(ctx, projectKey)
	if err == nil {
		data.Components = components

		// Aggregate issues by component
		for _, issue := range issues {
			componentKey := issue.Component
			if comp, exists := data.Components[componentKey]; exists {
				comp.Issues = append(comp.Issues, issue)
				data.Components[componentKey] = comp
			}
		}
	}

	// Get security hotspots
	hotspots, err := client.GetSecurityHotspots(ctx, projectKey)
	if err == nil {
		data.SecurityHotspots = hotspots
	}

	// Calculate issue statistics
	data.IssueStats = calculateIssueStats(issues, hotspots)

	return data, nil
}

func calculateIssueStats(issues []model.Issue, hotspots []model.SecurityHotspot) *model.IssueStats {
	stats := &model.IssueStats{
		TotalIssues:      len(issues),
		BySeverity:       make(map[string]int),
		ByType:           make(map[string]int),
		ByStatus:         make(map[string]int),
		ByResolution:     make(map[string]int),
		SecurityHotspots: len(hotspots),
	}

	for _, issue := range issues {
		stats.BySeverity[issue.Severity]++
		stats.ByType[issue.Type]++
		stats.ByStatus[issue.Status]++
		stats.ByResolution[issue.Resolution]++

		if issue.IsNew {
			stats.NewIssues++
		}
		if issue.Status == "RESOLVED" || issue.Status == "CLOSED" {
			stats.ResolvedIssues++
		}
	}

	return stats
}

func parseFloat(v interface{}) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case string:
		var f float64
		fmt.Sscanf(val, "%f", &f)
		return f
	default:
		return 0
	}
}

// GetMetricValue retrieves a specific metric value
func GetMetricValue(data *model.ProjectData, metricKey string) float64 {
	if val, ok := data.Measures[metricKey]; ok {
		return val
	}
	return 0
}

// GetFormattedMetric returns a human-readable metric value
func GetFormattedMetric(data *model.ProjectData, metricKey string, format string) string {
	val := GetMetricValue(data, metricKey)

	switch format {
	case "percent":
		return fmt.Sprintf("%.1f%%", val)
	case "count":
		return fmt.Sprintf("%.0f", val)
	case "time":
		// Convert minutes to human-readable format
		hours := int(val) / 60
		mins := int(val) % 60
		if hours > 0 {
			return fmt.Sprintf("%dh %dm", hours, mins)
		}
		return fmt.Sprintf("%dm", mins)
	default:
		return fmt.Sprintf("%.2f", val)
	}
}

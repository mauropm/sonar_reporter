package analyzer

import (
	"fmt"
	"sort"
	"strings"

	"github.com/clarify/sonar-reporter/internal/model"
)

// Analysis contains analyzed data about a project
type Analysis struct {
	OverallAssessment     string
	AssessmentReasons     []string
	ProjectHealth         HealthStatus
	RiskLevel             string
	CriticalFindings      int
	HighFindings          int
	BlockerFindings       int
	MediumFindings        int
	LowFindings           int
	FindingsByType        map[string]int
	FindingsByComponent   map[string]int
	FindingsByRule        map[string]*RuleAnalysis
	TopRisks              []string
	RecommendedActions    []string
	SecurityRating        string
	ReliabilityRating     string
	MaintainabilityRating string
	CoverageValue         float64
	DuplicationValue      float64
	TechnicalDebtValue    float64
	OpenVulnerabilities   int
	OpenBugs              int
	OpenCodeSmells        int
}

type HealthStatus int

const (
	HealthyStatus HealthStatus = iota
	AttentionRequired
	HighRisk
	Critical
)

type RuleAnalysis struct {
	Key                string
	Name               string
	Type               string
	Severity           string
	Occurrences        int
	AffectedComponents map[string]int
}

// Analyze performs analysis on project data
func Analyze(data *model.ProjectData) *Analysis {
	analysis := &Analysis{
		FindingsByType:      make(map[string]int),
		FindingsByComponent: make(map[string]int),
		FindingsByRule:      make(map[string]*RuleAnalysis),
		TopRisks:            []string{},
		RecommendedActions:  []string{},
	}

	if data.IssueStats != nil {
		analysis.CriticalFindings = data.IssueStats.BySeverity["CRITICAL"]
		analysis.HighFindings = data.IssueStats.BySeverity["HIGH"]
		analysis.BlockerFindings = data.IssueStats.BySeverity["BLOCKER"]
		analysis.MediumFindings = data.IssueStats.BySeverity["MEDIUM"]
		analysis.LowFindings = data.IssueStats.BySeverity["LOW"]

		for issueType, count := range data.IssueStats.ByType {
			analysis.FindingsByType[issueType] = count
			if issueType == "VULNERABILITY" {
				analysis.OpenVulnerabilities = count
			} else if issueType == "BUG" {
				analysis.OpenBugs = count
			} else if issueType == "CODE_SMELL" {
				analysis.OpenCodeSmells = count
			}
		}
	}

	// Calculate coverage
	if val, ok := data.Measures["coverage"]; ok {
		analysis.CoverageValue = val
	}

	// Calculate duplication
	if val, ok := data.Measures["duplicated_lines_density"]; ok {
		analysis.DuplicationValue = val
	}

	// Calculate technical debt
	if val, ok := data.Measures["technical_debt"]; ok {
		analysis.TechnicalDebtValue = val
	}

	// Extract ratings from measures
	if val, ok := data.Measures["security_rating"]; ok {
		analysis.SecurityRating = severityRating(val)
	}
	if val, ok := data.Measures["reliability_rating"]; ok {
		analysis.ReliabilityRating = severityRating(val)
	}
	if val, ok := data.Measures["sqale_rating"]; ok {
		analysis.MaintainabilityRating = severityRating(val)
	}

	// Analyze issues by component
	issuesByComponent := make(map[string]int)
	for _, issue := range data.Issues {
		if issue.Status != "CLOSED" && issue.Status != "RESOLVED" {
			component := extractFileName(issue.Component)
			issuesByComponent[component]++
			analysis.FindingsByComponent[component]++
		}
	}

	// Analyze rules
	for _, issue := range data.Issues {
		if issue.Status == "CLOSED" || issue.Status == "RESOLVED" {
			continue
		}
		key := issue.RuleKey
		if _, exists := analysis.FindingsByRule[key]; !exists {
			rule := data.Rules[key]
			ruleName := rule.Name
			if ruleName == "" {
				ruleName = key
			}
			normalizedSeverity := normalizeSeverity(issue.Severity)
			analysis.FindingsByRule[key] = &RuleAnalysis{
				Key:                key,
				Name:               ruleName,
				Type:               issue.Type,
				Severity:           normalizedSeverity,
				Occurrences:        0,
				AffectedComponents: make(map[string]int),
			}
		}
		analysis.FindingsByRule[key].Occurrences++
		component := extractFileName(issue.Component)
		analysis.FindingsByRule[key].AffectedComponents[component]++
	}

	// Determine assessment
	analysis.ProjectHealth, analysis.OverallAssessment, analysis.AssessmentReasons = determineAssessment(analysis, data)

	// Generate top risks
	analysis.TopRisks = generateTopRisks(analysis, data)

	// Generate recommended actions
	analysis.RecommendedActions = generateRecommendations(analysis, data)

	return analysis
}

func determineAssessment(analysis *Analysis, data *model.ProjectData) (HealthStatus, string, []string) {
	var reasons []string
	var health HealthStatus

	// Critical blockers
	if analysis.BlockerFindings > 0 {
		reasons = append(reasons, fmt.Sprintf("%d blocker findings remain unresolved", analysis.BlockerFindings))
	}

	// Critical vulnerabilities
	if analysis.CriticalFindings > 0 {
		reasons = append(reasons, fmt.Sprintf("%d critical findings remain open", analysis.CriticalFindings))
	}

	// Quality gate
	if data.QualityGate != nil && data.QualityGate.Status == "ERROR" {
		reasons = append(reasons, "Quality Gate is failing")
	}

	// Coverage
	if analysis.CoverageValue < 20 && data.Measures["coverage"] > 0 {
		reasons = append(reasons, fmt.Sprintf("Test coverage is critically low (%.1f%%)", analysis.CoverageValue))
	}

	// High severity issues
	if analysis.CriticalFindings+analysis.HighFindings > 50 {
		reasons = append(reasons, fmt.Sprintf("%d high-severity findings are open", analysis.CriticalFindings+analysis.HighFindings))
	}

	// Determine health status
	if len(reasons) == 0 {
		health = HealthyStatus
		return health, "HEALTHY", reasons
	}

	if analysis.BlockerFindings > 0 || analysis.CriticalFindings > 3 {
		health = Critical
		return health, "CRITICAL", reasons
	}

	if analysis.CriticalFindings > 0 || analysis.BlockerFindings > 0 {
		health = HighRisk
		return health, "HIGH RISK", reasons
	}

	if analysis.CoverageValue < 50 || analysis.HighFindings > 20 {
		health = HighRisk
		return health, "HIGH RISK", reasons
	}

	health = AttentionRequired
	return health, "ATTENTION REQUIRED", reasons
}

func generateTopRisks(analysis *Analysis, data *model.ProjectData) []string {
	var risks []string

	// Vulnerabilities
	if analysis.OpenVulnerabilities > 0 {
		risks = append(risks, fmt.Sprintf("Open vulnerabilities: %d", analysis.OpenVulnerabilities))
	}

	// Bugs
	if analysis.OpenBugs > 0 {
		risks = append(risks, fmt.Sprintf("Open bugs: %d", analysis.OpenBugs))
	}

	// Security hotspots
	if data.IssueStats.SecurityHotspots > 0 {
		risks = append(risks, fmt.Sprintf("Security hotspots: %d", data.IssueStats.SecurityHotspots))
	}

	// Coverage
	if analysis.CoverageValue < 50 {
		risks = append(risks, fmt.Sprintf("Low test coverage: %.1f%%", analysis.CoverageValue))
	}

	// Duplication
	if analysis.DuplicationValue > 10 {
		risks = append(risks, fmt.Sprintf("High code duplication: %.1f%%", analysis.DuplicationValue))
	}

	// Technical debt
	if analysis.TechnicalDebtValue > 100 {
		risks = append(risks, fmt.Sprintf("Significant technical debt: %.0f minutes", analysis.TechnicalDebtValue))
	}

	return risks
}

func generateRecommendations(analysis *Analysis, data *model.ProjectData) []string {
	var recommendations []string

	// Critical issues first
	if analysis.BlockerFindings > 0 {
		recommendations = append(recommendations, "Resolve all blocker findings immediately")
	}

	if analysis.CriticalFindings > 0 {
		recommendations = append(recommendations, fmt.Sprintf("Fix critical findings (%d open)", analysis.CriticalFindings))
	}

	// Vulnerabilities
	if analysis.OpenVulnerabilities > 0 {
		recommendations = append(recommendations, fmt.Sprintf("Address vulnerabilities (%d open)", analysis.OpenVulnerabilities))
	}

	// Bugs
	if analysis.OpenBugs > 0 && analysis.OpenBugs > analysis.OpenCodeSmells {
		recommendations = append(recommendations, fmt.Sprintf("Fix bugs (%d open)", analysis.OpenBugs))
	}

	// Coverage
	if analysis.CoverageValue < 50 {
		recommendations = append(recommendations, fmt.Sprintf("Improve test coverage (currently %.1f%%)", analysis.CoverageValue))
	}

	// Code quality
	if analysis.OpenCodeSmells > 20 {
		recommendations = append(recommendations, fmt.Sprintf("Refactor code smells (%d)", analysis.OpenCodeSmells))
	}

	// Duplication
	if analysis.DuplicationValue > 5 {
		recommendations = append(recommendations, fmt.Sprintf("Reduce code duplication (%.1f%%)", analysis.DuplicationValue))
	}

	return recommendations
}

func severityRating(val float64) string {
	if val == 1.0 {
		return "A"
	} else if val == 2.0 {
		return "B"
	} else if val == 3.0 {
		return "C"
	} else if val == 4.0 {
		return "D"
	} else if val == 5.0 {
		return "E"
	}
	return "UNKNOWN"
}

func extractFileName(componentKey string) string {
	parts := strings.Split(componentKey, ":")
	if len(parts) > 1 {
		return parts[len(parts)-1]
	}
	return componentKey
}

// normalizeSeverity converts SonarQube severity values to standard ones
func normalizeSeverity(severity string) string {
	switch severity {
	case "BLOCKER":
		return "BLOCKER"
	case "CRITICAL":
		return "CRITICAL"
	case "MAJOR":
		return "HIGH"
	case "MINOR":
		return "MEDIUM"
	case "INFO":
		return "LOW"
	default:
		return severity
	}
}

// GetRulesByOccurrence returns rules sorted by occurrence
func GetRulesByOccurrence(analysis *Analysis) []*RuleAnalysis {
	rules := make([]*RuleAnalysis, 0, len(analysis.FindingsByRule))
	for _, r := range analysis.FindingsByRule {
		rules = append(rules, r)
	}
	sort.Slice(rules, func(i, j int) bool {
		if rules[i].Severity != rules[j].Severity {
			severityOrder := map[string]int{"BLOCKER": 0, "CRITICAL": 1, "HIGH": 2, "MEDIUM": 3, "LOW": 4}
			return severityOrder[rules[i].Severity] < severityOrder[rules[j].Severity]
		}
		return rules[i].Occurrences > rules[j].Occurrences
	})
	return rules
}

// GetComponentsByRisk returns components sorted by risk
func GetComponentsByRisk(analysis *Analysis) []struct {
	Name       string
	IssueCount int
} {
	var components []struct {
		Name       string
		IssueCount int
	}
	for name, count := range analysis.FindingsByComponent {
		components = append(components, struct {
			Name       string
			IssueCount int
		}{name, count})
	}
	sort.Slice(components, func(i, j int) bool {
		return components[i].IssueCount > components[j].IssueCount
	})
	return components
}

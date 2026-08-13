package analyzer

import (
	"testing"
	"time"

	"github.com/clarify/sonar-reporter/internal/model"
)

func TestAnalyzeHealthyProject(t *testing.T) {
	data := &model.ProjectData{
		Project: &model.Project{
			Key:  "test",
			Name: "Test Project",
		},
		Measures: map[string]float64{
			"coverage":                 85.0,
			"duplicated_lines_density": 2.0,
			"technical_debt":           30,
			"security_rating":          1.0,
			"reliability_rating":       1.0,
			"sqale_rating":             1.0,
		},
		IssueStats: &model.IssueStats{
			TotalIssues: 5,
			BySeverity: map[string]int{
				"BLOCKER":  0,
				"CRITICAL": 0,
				"HIGH":     2,
				"MEDIUM":   2,
				"LOW":      1,
			},
			ByType: map[string]int{
				"BUG":        3,
				"CODE_SMELL": 2,
			},
			ByStatus:         map[string]int{"OPEN": 5},
			ByResolution:     map[string]int{},
			SecurityHotspots: 0,
		},
		Issues: []model.Issue{
			{
				Key:      "issue1",
				Type:     "BUG",
				Severity: "HIGH",
				Status:   "OPEN",
			},
		},
		Rules:            make(map[string]model.Rule),
		QualityGate:      &model.QualityGate{Status: "OK"},
		Components:       make(map[string]model.Component),
		SecurityHotspots: []model.SecurityHotspot{},
	}

	analysis := Analyze(data)

	if analysis.OverallAssessment != "HEALTHY" {
		t.Errorf("expected HEALTHY, got %s", analysis.OverallAssessment)
	}

	if analysis.CoverageValue != 85.0 {
		t.Errorf("expected coverage 85.0, got %.1f", analysis.CoverageValue)
	}
}

func TestAnalyzeCriticalProject(t *testing.T) {
	data := &model.ProjectData{
		Project: &model.Project{
			Key:  "test",
			Name: "Test Project",
		},
		Measures: map[string]float64{
			"coverage":                 10.0,
			"duplicated_lines_density": 15.0,
			"technical_debt":           500,
			"security_rating":          5.0,
			"reliability_rating":       5.0,
			"sqale_rating":             5.0,
		},
		IssueStats: &model.IssueStats{
			TotalIssues: 50,
			BySeverity: map[string]int{
				"BLOCKER":  3,
				"CRITICAL": 10,
				"HIGH":     15,
				"MEDIUM":   15,
				"LOW":      7,
			},
			ByType: map[string]int{
				"VULNERABILITY": 15,
				"BUG":           20,
				"CODE_SMELL":    15,
			},
			ByStatus:         map[string]int{"OPEN": 50},
			ByResolution:     map[string]int{},
			SecurityHotspots: 5,
		},
		Issues: []model.Issue{},
		Rules:  make(map[string]model.Rule),
		QualityGate: &model.QualityGate{
			Status: "ERROR",
			Conditions: []model.QualityGateCondition{
				{
					Metric: "coverage",
					Status: "ERROR",
				},
			},
		},
		Components:       make(map[string]model.Component),
		SecurityHotspots: []model.SecurityHotspot{},
	}

	analysis := Analyze(data)

	if analysis.OverallAssessment != "CRITICAL" {
		t.Errorf("expected CRITICAL, got %s", analysis.OverallAssessment)
	}

	if analysis.BlockerFindings != 3 {
		t.Errorf("expected 3 blockers, got %d", analysis.BlockerFindings)
	}

	if len(analysis.AssessmentReasons) == 0 {
		t.Errorf("expected assessment reasons")
	}
}

func TestSeverityRating(t *testing.T) {
	tests := []struct {
		val      float64
		expected string
	}{
		{1.0, "A"},
		{2.0, "B"},
		{3.0, "C"},
		{4.0, "D"},
		{5.0, "E"},
		{6.0, "UNKNOWN"},
	}

	for _, test := range tests {
		result := severityRating(test.val)
		if result != test.expected {
			t.Errorf("severityRating(%.1f) = %s, expected %s", test.val, result, test.expected)
		}
	}
}

func TestGetRulesByOccurrence(t *testing.T) {
	analysis := &Analysis{
		FindingsByRule: map[string]*RuleAnalysis{
			"rule1": {
				Key:         "rule1",
				Name:        "Rule 1",
				Severity:    "CRITICAL",
				Occurrences: 5,
			},
			"rule2": {
				Key:         "rule2",
				Name:        "Rule 2",
				Severity:    "HIGH",
				Occurrences: 3,
			},
			"rule3": {
				Key:         "rule3",
				Name:        "Rule 3",
				Severity:    "CRITICAL",
				Occurrences: 2,
			},
		},
	}

	rules := GetRulesByOccurrence(analysis)

	if len(rules) != 3 {
		t.Errorf("expected 3 rules, got %d", len(rules))
	}

	// Should be sorted by severity first (CRITICAL before HIGH), then by occurrences
	if rules[0].Severity != "CRITICAL" || rules[0].Occurrences != 5 {
		t.Errorf("first rule should be CRITICAL with 5 occurrences")
	}
}

func TestGetComponentsByRisk(t *testing.T) {
	analysis := &Analysis{
		FindingsByComponent: map[string]int{
			"src/api.go":      10,
			"src/database.go": 5,
			"src/utils.go":    3,
		},
	}

	components := GetComponentsByRisk(analysis)

	if len(components) != 3 {
		t.Errorf("expected 3 components, got %d", len(components))
	}

	// Should be sorted by issue count (descending)
	if components[0].Name != "src/api.go" || components[0].IssueCount != 10 {
		t.Errorf("first component should be src/api.go with 10 issues")
	}
}

func TestAnalyzeNewIssues(t *testing.T) {
	data := &model.ProjectData{
		Project:  &model.Project{Key: "test", Name: "Test"},
		Measures: map[string]float64{},
		IssueStats: &model.IssueStats{
			TotalIssues: 10,
			BySeverity: map[string]int{
				"BLOCKER":  0,
				"CRITICAL": 0,
				"HIGH":     3,
				"MEDIUM":   5,
				"LOW":      2,
			},
			ByType: map[string]int{
				"BUG":        5,
				"CODE_SMELL": 5,
			},
			ByStatus:         map[string]int{"OPEN": 10},
			ByResolution:     map[string]int{},
			SecurityHotspots: 0,
		},
		Issues: []model.Issue{
			{
				Key:          "issue1",
				Type:         "BUG",
				Severity:     "HIGH",
				Status:       "OPEN",
				IsNew:        true,
				CreationDate: time.Now(),
			},
		},
		Rules:            make(map[string]model.Rule),
		QualityGate:      &model.QualityGate{Status: "OK"},
		Components:       make(map[string]model.Component),
		SecurityHotspots: []model.SecurityHotspot{},
	}

	analysis := Analyze(data)

	if analysis.HighFindings != 3 {
		t.Errorf("expected 3 high findings, got %d", analysis.HighFindings)
	}
}

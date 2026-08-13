package reporter

import (
	"encoding/json"
	"fmt"

	"github.com/clarify/sonar-reporter/internal/analyzer"
	"github.com/clarify/sonar-reporter/internal/model"
)

type JSONReport struct {
	Project             *model.Project              `json:"project"`
	Analysis            JSONAnalysis                `json:"analysis"`
	Measures            map[string]float64          `json:"measures"`
	IssueStats          *model.IssueStats           `json:"issueStats"`
	Issues              []JSONIssue                 `json:"issues"`
	Rules               map[string]model.Rule       `json:"rules"`
	QualityGate         *model.QualityGate          `json:"qualityGate"`
	Components          map[string]model.Component  `json:"components"`
	SecurityHotspots    []model.SecurityHotspot     `json:"securityHotspots"`
	FindingsByRule      map[string]JSONRuleAnalysis `json:"findingsByRule"`
	FindingsByComponent map[string]int              `json:"findingsByComponent"`
}

type JSONAnalysis struct {
	OverallAssessment     string   `json:"overallAssessment"`
	AssessmentReasons     []string `json:"assessmentReasons"`
	ProjectHealth         string   `json:"projectHealth"`
	SecurityRating        string   `json:"securityRating"`
	ReliabilityRating     string   `json:"reliabilityRating"`
	MaintainabilityRating string   `json:"maintainabilityRating"`
	BlockerFindings       int      `json:"blockerFindings"`
	CriticalFindings      int      `json:"criticalFindings"`
	HighFindings          int      `json:"highFindings"`
	MediumFindings        int      `json:"mediumFindings"`
	LowFindings           int      `json:"lowFindings"`
	OpenVulnerabilities   int      `json:"openVulnerabilities"`
	OpenBugs              int      `json:"openBugs"`
	OpenCodeSmells        int      `json:"openCodeSmells"`
	CoverageValue         float64  `json:"coverageValue"`
	DuplicationValue      float64  `json:"duplicationValue"`
	TechnicalDebtValue    float64  `json:"technicalDebtValue"`
	TopRisks              []string `json:"topRisks"`
	RecommendedActions    []string `json:"recommendedActions"`
}

type JSONIssue struct {
	Key        string   `json:"key"`
	Type       string   `json:"type"`
	Severity   string   `json:"severity"`
	Status     string   `json:"status"`
	Resolution string   `json:"resolution"`
	Message    string   `json:"message"`
	RuleKey    string   `json:"ruleKey"`
	Component  string   `json:"component"`
	Line       int      `json:"line"`
	Author     string   `json:"author"`
	Assignee   string   `json:"assignee"`
	Tags       []string `json:"tags"`
	Effort     string   `json:"effort"`
	IsNew      bool     `json:"isNew"`
}

type JSONRuleAnalysis struct {
	Key                string         `json:"key"`
	Name               string         `json:"name"`
	Type               string         `json:"type"`
	Severity           string         `json:"severity"`
	Occurrences        int            `json:"occurrences"`
	AffectedComponents map[string]int `json:"affectedComponents"`
}

func generateJSONReport(data *model.ProjectData, analysis *analyzer.Analysis) string {
	// Convert issues to JSON format
	jsonIssues := make([]JSONIssue, len(data.Issues))
	for i, issue := range data.Issues {
		jsonIssues[i] = JSONIssue{
			Key:        issue.Key,
			Type:       issue.Type,
			Severity:   issue.Severity,
			Status:     issue.Status,
			Resolution: issue.Resolution,
			Message:    issue.Message,
			RuleKey:    issue.RuleKey,
			Component:  issue.Component,
			Line:       issue.Line,
			Author:     issue.Author,
			Assignee:   issue.Assignee,
			Tags:       issue.Tags,
			Effort:     issue.Effort,
			IsNew:      issue.IsNew,
		}
	}

	// Convert rule analysis to JSON format
	ruleAnalysis := make(map[string]JSONRuleAnalysis)
	for k, v := range analysis.FindingsByRule {
		ruleAnalysis[k] = JSONRuleAnalysis{
			Key:                v.Key,
			Name:               v.Name,
			Type:               v.Type,
			Severity:           v.Severity,
			Occurrences:        v.Occurrences,
			AffectedComponents: v.AffectedComponents,
		}
	}

	report := JSONReport{
		Project: data.Project,
		Analysis: JSONAnalysis{
			OverallAssessment:     analysis.OverallAssessment,
			AssessmentReasons:     analysis.AssessmentReasons,
			ProjectHealth:         fmt.Sprintf("%v", analysis.ProjectHealth),
			SecurityRating:        analysis.SecurityRating,
			ReliabilityRating:     analysis.ReliabilityRating,
			MaintainabilityRating: analysis.MaintainabilityRating,
			BlockerFindings:       analysis.BlockerFindings,
			CriticalFindings:      analysis.CriticalFindings,
			HighFindings:          analysis.HighFindings,
			MediumFindings:        analysis.MediumFindings,
			LowFindings:           analysis.LowFindings,
			OpenVulnerabilities:   analysis.OpenVulnerabilities,
			OpenBugs:              analysis.OpenBugs,
			OpenCodeSmells:        analysis.OpenCodeSmells,
			CoverageValue:         analysis.CoverageValue,
			DuplicationValue:      analysis.DuplicationValue,
			TechnicalDebtValue:    analysis.TechnicalDebtValue,
			TopRisks:              analysis.TopRisks,
			RecommendedActions:    analysis.RecommendedActions,
		},
		Measures:            data.Measures,
		IssueStats:          data.IssueStats,
		Issues:              jsonIssues,
		Rules:               data.Rules,
		QualityGate:         data.QualityGate,
		Components:          data.Components,
		SecurityHotspots:    data.SecurityHotspots,
		FindingsByRule:      ruleAnalysis,
		FindingsByComponent: analysis.FindingsByComponent,
	}

	// Marshal to JSON with indentation
	bytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Sprintf(`{"error": "%v"}`, err)
	}

	return string(bytes)
}

package model

import "time"

// ProjectData contains all information about a SonarQube project
type ProjectData struct {
	Project          *Project
	Measures         map[string]float64
	IssueStats       *IssueStats
	Issues           []Issue
	Rules            map[string]Rule
	QualityGate      *QualityGate
	Components       map[string]Component
	SecurityHotspots []SecurityHotspot
	Branches         []Branch
	PullRequests     []PullRequest
}

// Project represents a SonarQube project
type Project struct {
	Key               string    `json:"key"`
	Name              string    `json:"name"`
	Qualifier         string    `json:"qualifier"`
	Visibility        string    `json:"visibility"`
	LastAnalysisStr   string    `json:"lastAnalysisDate"`
	LastAnalysis      time.Time `json:"-"`
	Version           string    `json:"version"`
	Description       string    `json:"description"`
}

// IssueStats tracks count of issues by severity and type
type IssueStats struct {
	TotalIssues      int
	BySeverity       map[string]int
	ByType           map[string]int
	ByStatus         map[string]int
	ByResolution     map[string]int
	SecurityHotspots int
	NewIssues        int
	ResolvedIssues   int
}

// Issue represents a SonarQube issue
type Issue struct {
	Key           string
	Type          string
	Severity      string
	Status        string
	Resolution    string
	Message       string
	RuleKey       string
	RuleID        string
	Component     string
	Line          int
	TextRange     TextRange
	CreationDate  time.Time
	UpdateDate    time.Time
	Author        string
	Assignee      string
	Tags          []string
	Effort        string
	DebtRemaining int
	IsNew         bool
	Branch        string
	PullRequest   string
}

type TextRange struct {
	StartLine   int `json:"startLine"`
	EndLine     int `json:"endLine"`
	StartOffset int `json:"startOffset"`
	EndOffset   int `json:"endOffset"`
}

// Rule represents a SonarQube rule
type Rule struct {
	Key               string
	Name              string
	Severity          string
	Type              string
	Status            string
	Description       string
	RemediationTime   string
	Tags              []string
	Category          string
	SecurityStandards []string
	HTMLDescription   string
	Notes             string
	DebtRemediationFn string
}

// QualityGate represents the Quality Gate status
type QualityGate struct {
	Name       string
	Status     string
	IsBuiltIn  bool
	Conditions []QualityGateCondition
}

type QualityGateCondition struct {
	Metric           string
	Operator         string
	Value            string
	Status           string
	ErrorThreshold   string
	WarningThreshold string
	Actual           string
}

// Component represents a file or module
type Component struct {
	Key       string
	Name      string
	Path      string
	Qualifier string
	Language  string
	Measures  map[string]interface{}
	Issues    []Issue
}

// SecurityHotspot represents a security hotspot
type SecurityHotspot struct {
	Key                      string
	Component                string
	Status                   string
	Resolution               string
	Line                     int
	Message                  string
	RuleKey                  string
	RuleID                   string
	CreationDate             time.Time
	UpdateDate               time.Time
	ReviewedAt               *time.Time
	Author                   string
	Tags                     []string
	VulnerabilityProbability string
}

// Branch represents a branch
type Branch struct {
	Name   string
	IsMain bool
	Status string
}

// PullRequest represents a pull request
type PullRequest struct {
	Key    string
	Title  string
	Status string
	URL    string
}

// StatusResponse from SonarQube
type StatusResponse struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Status  string `json:"status"`
}

// Measures is the response from measures/component
type MeasuresResponse struct {
	Component Component `json:"component"`
}

// Measure represents a single measure
type Measure struct {
	Key       string   `json:"key"`
	Value     string   `json:"value"`
	Metric    string   `json:"metric"`
	Bestvalue bool     `json:"bestValue"`
	Period    Period   `json:"period,omitempty"`
	Periods   []Period `json:"periods,omitempty"`
}

type Period struct {
	Index     int    `json:"index"`
	Value     string `json:"value"`
	BestValue bool   `json:"bestValue"`
}

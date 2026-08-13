package sonar

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/clarify/sonar-reporter/internal/model"
)

// Client is a SonarQube API client
type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
	verbose    bool
}

// NewClient creates a new SonarQube API client
func NewClient(baseURL, token string, verbose bool) *Client {
	baseURL = strings.TrimSuffix(baseURL, "/")
	return &Client{
		baseURL: baseURL,
		token:   token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		verbose: verbose,
	}
}

// GetStatus retrieves the system status
func (c *Client) GetStatus(ctx context.Context) (*model.StatusResponse, error) {
	var status model.StatusResponse
	if err := c.get(ctx, "/api/system/status", &status); err != nil {
		return nil, err
	}
	return &status, nil
}

// GetProject retrieves project information
func (c *Client) GetProject(ctx context.Context, projectKey string) (*model.Project, error) {
	url := fmt.Sprintf("/api/projects/search?projects=%s", projectKey)
	var resp struct {
		Components []model.Project `json:"components"`
	}
	if err := c.get(ctx, url, &resp); err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	if len(resp.Components) == 0 {
		return nil, fmt.Errorf("project not found")
	}
	// Parse the LastAnalysisStr timestamp
	project := &resp.Components[0]
	if project.LastAnalysisStr != "" {
		t, _ := parseTime(project.LastAnalysisStr)
		project.LastAnalysis = t
	}
	return project, nil
}

// GetMeasures retrieves metrics for a component
func (c *Client) GetMeasures(ctx context.Context, componentKey string, metrics []string) (map[string]interface{}, error) {
	metricStr := strings.Join(metrics, ",")
	url := fmt.Sprintf("/api/measures/component?component=%s&metricKeys=%s&additionalFields=changelog,period", componentKey, metricStr)

	var resp struct {
		Component struct {
			Measures []struct {
				Metric string                 `json:"metric"`
				Value  string                 `json:"value"`
				Period map[string]interface{} `json:"period"`
			} `json:"measures"`
		} `json:"component"`
	}

	if err := c.get(ctx, url, &resp); err != nil {
		return nil, fmt.Errorf("failed to get measures: %w", err)
	}

	result := make(map[string]interface{})
	for _, m := range resp.Component.Measures {
		result[m.Metric] = m.Value
	}
	return result, nil
}

// GetIssues retrieves issues with pagination
func (c *Client) GetIssues(ctx context.Context, componentKey string, opts map[string]string) ([]model.Issue, error) {
	var issues []model.Issue
	pageSize := 500
	pageIndex := 1

	for {
		url := fmt.Sprintf("/api/issues/search?componentKeys=%s&p=%d&ps=%d&additionalFields=transitions,actions,users", componentKey, pageIndex, pageSize)
		for k, v := range opts {
			url += fmt.Sprintf("&%s=%s", k, v)
		}

		var resp struct {
			Issues []struct {
				Key           string          `json:"key"`
				Type          string          `json:"type"`
				Severity      string          `json:"severity"`
				Status        string          `json:"status"`
				Resolution    string          `json:"resolution"`
				Message       string          `json:"message"`
				Rule          string          `json:"rule"`
				Component     string          `json:"component"`
				Line          int             `json:"line"`
				TextRange     model.TextRange `json:"textRange"`
				CreationDate  string          `json:"creationDate"`
				UpdateDate    string          `json:"updateDate"`
				Author        string          `json:"author"`
				Assignee      string          `json:"assignee"`
				Tags          []string        `json:"tags"`
				Effort        string          `json:"effort"`
				DebtRemaining int             `json:"debtRemaining"`
				IsNew         bool            `json:"isNew"`
				Branch        string          `json:"branch"`
				PullRequest   string          `json:"pullRequest"`
			} `json:"issues"`
			Paging struct {
				PageIndex int `json:"pageIndex"`
				PageSize  int `json:"pageSize"`
				Total     int `json:"total"`
			} `json:"paging"`
		}

		if err := c.get(ctx, url, &resp); err != nil {
			return nil, fmt.Errorf("failed to get issues: %w", err)
		}

		for _, i := range resp.Issues {
			// Only include issues for the specified project
			if !strings.HasPrefix(i.Component, componentKey) {
				continue
			}

			creationDate, _ := parseTime(i.CreationDate)
			updateDate, _ := parseTime(i.UpdateDate)

			severity := normalizeSeverity(i.Severity)
			issue := model.Issue{
				Key:           i.Key,
				Type:          i.Type,
				Severity:      severity,
				Status:        i.Status,
				Resolution:    i.Resolution,
				Message:       i.Message,
				RuleKey:       i.Rule,
				Component:     i.Component,
				Line:          i.Line,
				TextRange:     i.TextRange,
				CreationDate:  creationDate,
				UpdateDate:    updateDate,
				Author:        i.Author,
				Assignee:      i.Assignee,
				Tags:          i.Tags,
				Effort:        i.Effort,
				DebtRemaining: i.DebtRemaining,
				IsNew:         i.IsNew,
				Branch:        i.Branch,
				PullRequest:   i.PullRequest,
			}
			issues = append(issues, issue)
		}

		if pageIndex*pageSize >= resp.Paging.Total {
			break
		}
		pageIndex++
	}

	return issues, nil
}

// GetRules retrieves rule details
func (c *Client) GetRules(ctx context.Context, ruleKeys []string) (map[string]model.Rule, error) {
	rules := make(map[string]model.Rule)

	// If no specific rules requested, return empty
	if len(ruleKeys) == 0 {
		return rules, nil
	}

	pageSize := 500
	pageIndex := 1
	ruleKeysStr := strings.Join(ruleKeys, ",")

	for {
		url := fmt.Sprintf("/api/rules/search?p=%d&ps=%d&f=name,severity,type,status,htmlDesc,remediationFunction&keys=%s", pageIndex, pageSize, ruleKeysStr)

		var resp struct {
			Rules []struct {
				Key                 string   `json:"key"`
				Name                string   `json:"name"`
				Severity            string   `json:"severity"`
				Type                string   `json:"type"`
				Status              string   `json:"status"`
				HTMLDescription     string   `json:"htmlDesc"`
				Tags                []string `json:"tags"`
				RemediationFunction string   `json:"remediationFunction"`
			} `json:"rules"`
			Paging struct {
				PageIndex int `json:"pageIndex"`
				PageSize  int `json:"pageSize"`
				Total     int `json:"total"`
			} `json:"paging"`
		}

		if err := c.get(ctx, url, &resp); err != nil {
			return nil, fmt.Errorf("failed to get rules: %w", err)
		}

		for _, r := range resp.Rules {
			rules[r.Key] = model.Rule{
				Key:               r.Key,
				Name:              r.Name,
				Severity:          r.Severity,
				Type:              r.Type,
				Status:            r.Status,
				HTMLDescription:   r.HTMLDescription,
				Tags:              r.Tags,
				DebtRemediationFn: r.RemediationFunction,
			}
		}

		if pageIndex*pageSize >= resp.Paging.Total {
			break
		}
		pageIndex++
	}

	return rules, nil
}

// GetQualityGate retrieves the quality gate status
func (c *Client) GetQualityGate(ctx context.Context, projectKey string) (*model.QualityGate, error) {
	url := fmt.Sprintf("/api/qualitygates/project_status?projectKey=%s", projectKey)

	var resp struct {
		ProjectStatus struct {
			Status     string `json:"status"`
			Conditions []struct {
				Metric           string `json:"metric"`
				Operator         string `json:"operator"`
				Value            string `json:"value"`
				Status           string `json:"status"`
				ErrorThreshold   string `json:"errorThreshold"`
				WarningThreshold string `json:"warningThreshold"`
				Actual           string `json:"actual"`
			} `json:"conditions"`
			IgnoredConditions bool `json:"ignoredConditions"`
		} `json:"projectStatus"`
		QualityGate struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"qualityGate"`
	}

	if err := c.get(ctx, url, &resp); err != nil {
		return nil, fmt.Errorf("failed to get quality gate: %w", err)
	}

	qg := &model.QualityGate{
		Name:   resp.QualityGate.Name,
		Status: resp.ProjectStatus.Status,
	}

	for _, c := range resp.ProjectStatus.Conditions {
		qg.Conditions = append(qg.Conditions, model.QualityGateCondition{
			Metric:           c.Metric,
			Operator:         c.Operator,
			Value:            c.Value,
			Status:           c.Status,
			ErrorThreshold:   c.ErrorThreshold,
			WarningThreshold: c.WarningThreshold,
			Actual:           c.Actual,
		})
	}

	return qg, nil
}

// GetComponents retrieves all components (files) for a project
func (c *Client) GetComponents(ctx context.Context, projectKey string) (map[string]model.Component, error) {
	components := make(map[string]model.Component)
	pageSize := 500
	pageIndex := 1

	for {
		url := fmt.Sprintf("/api/components/tree?component=%s&p=%d&ps=%d&qualifiers=FIL,UTS", projectKey, pageIndex, pageSize)

		var resp struct {
			Components []struct {
				Key       string `json:"key"`
				Name      string `json:"name"`
				Path      string `json:"path"`
				Qualifier string `json:"qualifier"`
				Language  string `json:"language"`
			} `json:"components"`
			Paging struct {
				PageIndex int `json:"pageIndex"`
				PageSize  int `json:"pageSize"`
				Total     int `json:"total"`
			} `json:"paging"`
		}

		if err := c.get(ctx, url, &resp); err != nil {
			return nil, fmt.Errorf("failed to get components: %w", err)
		}

		for _, c := range resp.Components {
			components[c.Key] = model.Component{
				Key:       c.Key,
				Name:      c.Name,
				Path:      c.Path,
				Qualifier: c.Qualifier,
				Language:  c.Language,
				Measures:  make(map[string]interface{}),
				Issues:    []model.Issue{},
			}
		}

		if pageIndex*pageSize >= resp.Paging.Total {
			break
		}
		pageIndex++
	}

	return components, nil
}

// GetSecurityHotspots retrieves security hotspots
func (c *Client) GetSecurityHotspots(ctx context.Context, projectKey string) ([]model.SecurityHotspot, error) {
	var hotspots []model.SecurityHotspot
	pageSize := 500
	pageIndex := 1

	for {
		url := fmt.Sprintf("/api/hotspots/search?project=%s&p=%d&ps=%d", projectKey, pageIndex, pageSize)

		var resp struct {
			Hotspots []struct {
				Key                      string   `json:"key"`
				Component                string   `json:"component"`
				Status                   string   `json:"status"`
				Resolution               string   `json:"resolution"`
				Line                     int      `json:"line"`
				Message                  string   `json:"message"`
				Rule                     string   `json:"rule"`
				CreationDate             string   `json:"creationDate"`
				UpdateDate               string   `json:"updateDate"`
				Author                   string   `json:"author"`
				Tags                     []string `json:"tags"`
				VulnerabilityProbability string   `json:"vulnerabilityProbability"`
			} `json:"hotspots"`
			Paging struct {
				PageIndex int `json:"pageIndex"`
				PageSize  int `json:"pageSize"`
				Total     int `json:"total"`
			} `json:"paging"`
		}

		if err := c.get(ctx, url, &resp); err != nil {
			return nil, fmt.Errorf("failed to get security hotspots: %w", err)
		}

		for _, h := range resp.Hotspots {
			// Only include hotspots for the specified project
			if !strings.HasPrefix(h.Component, projectKey) {
				continue
			}

			creationDate, _ := parseTime(h.CreationDate)
			updateDate, _ := parseTime(h.UpdateDate)

			hotspot := model.SecurityHotspot{
				Key:                      h.Key,
				Component:                h.Component,
				Status:                   h.Status,
				Resolution:               h.Resolution,
				Line:                     h.Line,
				Message:                  h.Message,
				RuleKey:                  h.Rule,
				CreationDate:             creationDate,
				UpdateDate:               updateDate,
				Author:                   h.Author,
				Tags:                     h.Tags,
				VulnerabilityProbability: h.VulnerabilityProbability,
			}
			hotspots = append(hotspots, hotspot)
		}

		if pageIndex*pageSize >= resp.Paging.Total {
			break
		}
		pageIndex++
	}

	return hotspots, nil
}

// get performs a GET request and unmarshals JSON response
func (c *Client) get(ctx context.Context, path string, v interface{}) error {
	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}

	if c.token != "" {
		req.SetBasicAuth(c.token, "")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("authentication failed: check token")
	}
	if resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf("access forbidden: insufficient permissions")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("API error: %d %s", resp.StatusCode, string(body))
	}

	return json.Unmarshal(body, v)
}

// parseTime handles various RFC3339 timestamp formats from SonarQube
func parseTime(timeStr string) (time.Time, error) {
	if timeStr == "" {
		return time.Time{}, nil
	}
	// Try RFC3339 format first (2006-01-02T15:04:05Z07:00)
	if t, err := time.Parse(time.RFC3339, timeStr); err == nil {
		return t, nil
	}
	// Try format with +0000 instead of Z (2006-01-02T15:04:05+0000)
	if t, err := time.Parse("2006-01-02T15:04:05-0700", timeStr); err == nil {
		return t, nil
	}
	// Try format with Z suffix (2006-01-02T15:04:05Z)
	if t, err := time.Parse("2006-01-02T15:04:05Z", timeStr); err == nil {
		return t, nil
	}
	// If all else fails, return zero time
	return time.Time{}, fmt.Errorf("unable to parse time: %s", timeStr)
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

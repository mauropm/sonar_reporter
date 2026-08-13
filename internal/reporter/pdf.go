package reporter

import (
	"fmt"

	"github.com/jung-kurt/gofpdf"
	"github.com/clarify/sonar-reporter/internal/analyzer"
	"github.com/clarify/sonar-reporter/internal/model"
)

func generatePDFReportFile(filePath string, data *model.ProjectData, analysis *analyzer.Analysis) error {
	pdf := generatePDFReport(data, analysis)
	return pdf.OutputFileAndClose(filePath)
}

func generatePDFReport(data *model.ProjectData, analysis *analyzer.Analysis) *gofpdf.Fpdf {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Define colors (RGB)
	colorHeader := [3]int{25, 118, 210}   // Blue
	colorCritical := [3]int{211, 47, 47}  // Red
	colorHigh := [3]int{245, 127, 23}     // Orange
	colorMedium := [3]int{255, 193, 7}    // Yellow
	colorLow := [3]int{56, 142, 60}       // Green
	colorText := [3]int{33, 33, 33}       // Dark gray
	colorLightBg := [3]int{245, 245, 245} // Light gray

	// Title section
	pdf.SetFont("Arial", "B", 24)
	pdf.SetTextColor(colorHeader[0], colorHeader[1], colorHeader[2])
	pdf.CellFormat(0, 15, "SonarQube Analysis Report", "", 1, "C", false, 0, "")

	// Project info
	pdf.SetFont("Arial", "", 11)
	pdf.SetTextColor(colorText[0], colorText[1], colorText[2])
	pdf.CellFormat(0, 8, fmt.Sprintf("Project: %s (%s)", data.Project.Name, data.Project.Key), "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 8, "SonarQube Version: 26.8.0.126808", "", 1, "C", false, 0, "")
	pdf.Ln(5)

	// Executive Summary Section
	addPDFSection(pdf, "Executive Summary", colorHeader)

	// Quality Gate Status
	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(40, 7, "Quality Gate:", "", 0, "L", false, 0, "")
	pdf.SetFont("Arial", "", 11)
	pdf.CellFormat(0, 7, qgStatus(data.QualityGate), "", 1, "L", false, 0, "")

	// Ratings
	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(40, 7, "Quality Ratings:", "", 0, "L", false, 0, "")
	pdf.SetFont("Arial", "", 11)
	pdf.CellFormat(0, 7, fmt.Sprintf("Security: %s  |  Reliability: %s  |  Maintainability: %s",
		analysis.SecurityRating, analysis.ReliabilityRating, analysis.MaintainabilityRating), "", 1, "L", false, 0, "")
	pdf.Ln(3)

	// Severity Distribution Table
	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(0, 8, "Finding Summary by Severity:", "", 1, "L", false, 0, "")

	totalIssues := analysis.BlockerFindings + analysis.CriticalFindings + analysis.HighFindings + analysis.MediumFindings + analysis.LowFindings
	severities := []struct {
		name  string
		count int
		color [3]int
	}{
		{"BLOCKER", analysis.BlockerFindings, colorCritical},
		{"CRITICAL", analysis.CriticalFindings, colorCritical},
		{"HIGH", analysis.HighFindings, colorHigh},
		{"MEDIUM", analysis.MediumFindings, colorMedium},
		{"LOW", analysis.LowFindings, colorLow},
	}

	for _, sev := range severities {
		percent := 0.0
		if totalIssues > 0 {
			percent = float64(sev.count) / float64(totalIssues) * 100
		}

		pdf.SetFont("Arial", "", 10)
		pdf.SetFillColor(sev.color[0], sev.color[1], sev.color[2])
		pdf.SetTextColor(255, 255, 255)
		pdf.CellFormat(30, 6, sev.name, "1", 0, "C", true, 0, "")
		pdf.SetTextColor(colorText[0], colorText[1], colorText[2])
		pdf.SetFillColor(colorLightBg[0], colorLightBg[1], colorLightBg[2])
		pdf.CellFormat(25, 6, fmt.Sprintf("%d", sev.count), "1", 0, "C", true, 0, "")
		pdf.CellFormat(40, 6, fmt.Sprintf("%.1f%%", percent), "1", 1, "C", true, 0, "")
	}
	pdf.Ln(3)

	// Key Metrics
	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(0, 8, "Key Metrics:", "", 1, "L", false, 0, "")

	pdf.SetFont("Arial", "", 10)
	metrics := []struct {
		label string
		value string
	}{
		{"Test Coverage:", fmt.Sprintf("%.1f%%", analysis.CoverageValue)},
		{"Code Duplication:", fmt.Sprintf("%.1f%%", analysis.DuplicationValue)},
		{"Technical Debt:", fmt.Sprintf("%.0f minutes", analysis.TechnicalDebtValue)},
		{"Security Hotspots:", fmt.Sprintf("%d", data.IssueStats.SecurityHotspots)},
	}

	for _, m := range metrics {
		pdf.CellFormat(50, 6, m.label, "", 0, "L", false, 0, "")
		pdf.CellFormat(0, 6, m.value, "", 1, "L", false, 0, "")
	}
	pdf.Ln(3)

	// Top Risks
	if len(analysis.TopRisks) > 0 {
		pdf.SetFont("Arial", "B", 11)
		pdf.CellFormat(0, 8, "Main Risks:", "", 1, "L", false, 0, "")
		pdf.SetFont("Arial", "", 10)
		for _, risk := range analysis.TopRisks {
			pdf.SetX(10)
			pdf.MultiCell(190, 6, "• "+risk, "", "L", false)
		}
		pdf.Ln(2)
	}

	// Recommendations
	if len(analysis.RecommendedActions) > 0 {
		pdf.SetFont("Arial", "B", 11)
		pdf.CellFormat(0, 8, "Recommended Actions:", "", 1, "L", false, 0, "")
		pdf.SetFont("Arial", "", 10)
		for i, action := range analysis.RecommendedActions {
			pdf.SetX(10)
			pdf.MultiCell(190, 6, fmt.Sprintf("%d. %s", i+1, action), "", "L", false)
		}
		pdf.Ln(2)
	}

	// Issues by Type
	pdf.AddPage()
	addPDFSection(pdf, "Issues by Type", colorHeader)

	pdf.SetFont("Arial", "", 10)
	for issueType, count := range analysis.FindingsByType {
		pdf.CellFormat(50, 6, issueType+":", "", 0, "L", false, 0, "")
		pdf.CellFormat(0, 6, fmt.Sprintf("%d", count), "", 1, "L", false, 0, "")
	}
	pdf.Ln(3)

	// Top Rules
	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(0, 8, "Most Common Issues (Rules):", "", 1, "L", false, 0, "")

	rules := analyzer.GetRulesByOccurrence(analysis)
	pdf.SetFont("Arial", "", 9)
	pdf.SetFillColor(colorHeader[0], colorHeader[1], colorHeader[2])
	pdf.SetTextColor(255, 255, 255)
	pdf.CellFormat(80, 6, "Rule", "1", 0, "L", true, 0, "")
	pdf.CellFormat(25, 6, "Severity", "1", 0, "C", true, 0, "")
	pdf.CellFormat(25, 6, "Count", "1", 0, "C", true, 0, "")
	pdf.CellFormat(30, 6, "Files", "1", 1, "C", true, 0, "")

	pdf.SetTextColor(colorText[0], colorText[1], colorText[2])
	for i, rule := range rules {
		if i >= 20 {
			break
		}
		pdf.SetFont("Arial", "", 9)
		ruleName := rule.Name
		if ruleName == "" {
			ruleName = rule.Key
		}
		if len(ruleName) > 35 {
			ruleName = ruleName[:35] + "..."
		}

		// Alternate row colors
		if i%2 == 0 {
			pdf.SetFillColor(colorLightBg[0], colorLightBg[1], colorLightBg[2])
		} else {
			pdf.SetFillColor(255, 255, 255)
		}

		pdf.CellFormat(80, 6, ruleName, "1", 0, "L", true, 0, "")
		pdf.CellFormat(25, 6, rule.Severity, "1", 0, "C", true, 0, "")
		pdf.CellFormat(25, 6, fmt.Sprintf("%d", rule.Occurrences), "1", 0, "C", true, 0, "")
		pdf.CellFormat(30, 6, fmt.Sprintf("%d", len(rule.AffectedComponents)), "1", 1, "C", true, 0, "")
	}

	return pdf
}

func addPDFSection(pdf *gofpdf.Fpdf, title string, color [3]int) {
	pdf.SetFont("Arial", "B", 13)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFillColor(color[0], color[1], color[2])
	pdf.CellFormat(0, 10, title, "", 1, "L", true, 0, "")
	pdf.SetTextColor(33, 33, 33)
	pdf.Ln(2)
}

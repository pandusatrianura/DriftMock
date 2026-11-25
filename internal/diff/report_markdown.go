package diff

import (
	"fmt"
	"strings"
	"time"

	"github.com/pandusatrianura/driftmock/internal/model"
)

// GenerateMarkdownReport formats a collection of DiffReports into a GitHub Flavored Markdown document.
func GenerateMarkdownReport(targetBaseURL string, reports []*model.DiffReport, duration time.Duration) string {
	totalEndpoints := len(reports)
	passedEndpoints := 0
	failedEndpoints := 0
	totalBreaking := 0
	totalWarnings := 0
	totalAdditions := 0

	for _, rep := range reports {
		breaking := rep.BreakingCount()
		warnings := rep.WarningCount()
		additions := rep.AdditionCount()

		totalBreaking += breaking
		totalWarnings += warnings
		totalAdditions += additions

		if breaking == 0 {
			passedEndpoints++
		} else {
			failedEndpoints++
		}
	}

	var sb strings.Builder
	sb.WriteString("# 🔍 DriftMock Contract Drift Report\n\n")

	statusBadge := "🟢 **PASSED** (No breaking changes detected)"
	if totalBreaking > 0 {
		statusBadge = "🔴 **FAILED** (Breaking contract changes detected)"
	}

	sb.WriteString(fmt.Sprintf("> **Target:** `%s`  \n", targetBaseURL))
	sb.WriteString(fmt.Sprintf("> **Status:** %s  \n", statusBadge))
	sb.WriteString(fmt.Sprintf("> **Duration:** `%v`  \n\n", duration.Round(time.Millisecond)))

	sb.WriteString("## 📊 Summary Metrics\n\n")
	sb.WriteString("| Endpoints Checked | Passed | Failed (Breaking) | Warnings | Additions |\n")
	sb.WriteString("| :---: | :---: | :---: | :---: | :---: |\n")
	sb.WriteString(fmt.Sprintf("| %d | %d | %d | %d | %d |\n\n",
		totalEndpoints, passedEndpoints, failedEndpoints, totalWarnings, totalAdditions))

	sb.WriteString("## 📋 Endpoint Results\n\n")
	sb.WriteString("| Method | Path | Status | Diff Details |\n")
	sb.WriteString("| :--- | :--- | :---: | :--- |\n")

	for _, rep := range reports {
		statusStr := "🟢 PASS"
		if rep.HasBreaking() {
			statusStr = "🔴 FAIL"
		} else if rep.WarningCount() > 0 {
			statusStr = "🟡 WARN"
		}

		diffsSummary := "0 differences"
		parts := make([]string, 0)
		if rep.BreakingCount() > 0 {
			parts = append(parts, fmt.Sprintf("%d breaking", rep.BreakingCount()))
		}
		if rep.WarningCount() > 0 {
			parts = append(parts, fmt.Sprintf("%d warning", rep.WarningCount()))
		}
		if rep.AdditionCount() > 0 {
			parts = append(parts, fmt.Sprintf("%d addition", rep.AdditionCount()))
		}
		if len(parts) > 0 {
			diffsSummary = strings.Join(parts, ", ")
		}

		sb.WriteString(fmt.Sprintf("| `%s` | `%s` | %s | %s |\n",
			rep.Method, rep.Path, statusStr, diffsSummary))
	}

	// Collapsible Details for breaking/warning/addition changes
	hasDiffs := false
	for _, rep := range reports {
		if len(rep.Items) > 0 {
			hasDiffs = true
			break
		}
	}

	if hasDiffs {
		sb.WriteString("\n<details>\n<summary><strong>🔍 Detailed Differences (Click to expand)</strong></summary>\n\n")
		for _, rep := range reports {
			if len(rep.Items) == 0 {
				continue
			}
			sb.WriteString(fmt.Sprintf("### `%s %s` (Stub: `%s`)\n\n", rep.Method, rep.Path, rep.StubID))
			for _, item := range rep.Items {
				icon := "🟢"
				switch item.Severity {
				case model.SeverityBreaking:
					icon = "🔴"
				case model.SeverityWarning:
					icon = "🟡"
				}
				sb.WriteString(fmt.Sprintf("- %s **[%s]** `%s`: %s\n", icon, item.Severity, item.Field, item.Message))
			}
			sb.WriteString("\n")
		}
		sb.WriteString("</details>\n")
	}

	return sb.String()
}

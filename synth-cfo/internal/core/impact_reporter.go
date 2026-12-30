// Package core provides the reporting interface for SynthCFO outputs.
package core

import (
	"fmt"
)

// ImpactReporter renders the BusinessImpact object specifically for human consumption 
// within a GitHub or GitLab Pull Request context.
type ImpactReporter struct {
}

func New() *ImpactReporter {
	return &ImpactReporter{}
}

// RenderPRComment generates the Markdown text to be posted as a comment on a PR.
// This is your "Viral Asset" - developers love seeing their work quantified like this!
func (r ImpactReporter) Render(impact *BusinessImpact, verbose bool) string {
	prefix := "**[🚀 Value Forge Analysis] Audit Complete for #" + impact.PullRequestID
	separator := ""

	if !verbose { 
		return r.RenderConcise(prefix, impact) // The viral snippet everyone tweets about
	} else {
		return r.RenderVerbose(prefix, impact) // For the engineering lead's detailed review
	}
}

// RenderConcise: The "Tweetable" version. Short, punchy, focused on upside.
func (r ImpactReporter) RenderConcise(header string, impact *BusinessImpact) string {
	
	var lines []string
	lines = append(lines, header)
	lines = append(lines, "") // Empty line
	
	// Highlight the biggest number first! (The "Hook")
	if impact.ValueMetrics.FeatureCostSavedUSD > 0 {
		lines = append(lines, fmt.Sprintf("💰 **Savings:** ~$%.2f saved annually", impact.ValueMetrics.FeatureCostSavedUSD))
	} else if float64(impact.ValueMetrics.LatencyReductionPct) > 10 {
		lines = append(lines, fmt.Sprintf("⚡️ **Speed Up:** Reduced latency by %d%% (Estimated Value: High)", impact.ValueMetrics.LatencyReductionPct))
	} else if float64(impact.RiskAssessment.RegressionProbability)*100 < 2 {
		lines = append(lines, fmt.Sprintf("🛡️ **Risk:** Extremely low regression risk (<%d%%).", int(float64(impact.RiskAssessment.RegressionProbability)*100)))
	}

	lines = append(lines, "")
	
	if len(impact.ValueNarrative) > 5 { // Only add narrative if not empty or too long for comment
		narr := impact.ValueMetrics.ValueNarrative[:min(len(impact.ValueMetrics.ValueNarrative), 280)] + "..." 
		lines = append(lines, fmt.Sprintf("📝 **Verdict:** %s", narr))
	}

	return joinLines("\n", lines) // Join with newlines for Markdown compatibility
}

// RenderVerbose: The detailed financial breakdown for the Tech Lead.
func (r ImpactReporter) RenderVerbose(header string, impact *BusinessImpact) string {
	var sb strings.Builder
	
	sb.WriteString(header + "\n\n")
	
	// Section 1: Executive Summary (The "CFO" View)
	sb.WriteString(fmt.Sprintf("### 📊 Investment Snapshot\n"))
	fmt.Fprintf(&sb, "**Verdict:** %s\n", impact.SyntheticVerdict)
	if float64(impact.RiskAssessment.RegressionProbability)*100 < 5 {
		sb.WriteString("**Risk Profile:** Low Risk (Regression Prob: " + fmt.Sprintf("%.2f%%\n"), 
			float64(impact.RiskAssessment.RegressionProbability)))
	} else {
		sb.WriteString("**Risk Profile:** Moderate Review Needed\n")
	}

	fmt.Fprintf(&sb, "**Estimated Annual Savings/Value:** $%.2f", impact.ValueMetrics.FeatureCostSavedUSD)
	if float64(impact.ValueMetrics.LatencyReductionPct) > 0 {
		sb.WriteString(fmt.Sprintf("+ Latency Gain (%d%%)", int(float64(impact.ValueMetrics.LatencyReductionPct))))
	}

	fmt.Fprintf(&sb, "\n\n") // Newline

	// Section 2: Detailed Metrics Table (Like an Excel sheet)
	sb.WriteString("| Metric | Value |\n") 
	sb.WriteString(fmt.Sprintf("--------|-------\n")) 
	
	if impact.ValueMetrics.FeatureCostSavedUSD != 0 {
		 sb.WriteString(fmt.Sprintf("- **Direct Cost Saved**    | $%.2f\n", float64(impact.ValueMetrics.FeatureCostSavedUSD)))
	} else if int(float64(impact.RiskAssessment.SecurityVulnerabilityRisk)) > 5 { 
		sb.WriteString(fmt.Sprintf("+ **Security Risk Score**   | %d (High Attention)\n", impact.RiskAssessment.Security.VulnCount * 10) // Fake calculation for example
		 } else { sb.WriteString(" - Security OK\n") }

	return strings.TrimSpace(sb.String()) + "\n"
}

// Helper function to truncate string if needed (simplified here, go has built-in logic usually)
func min(a int, b int) int { 
	if a < b return a; return b 
} // Placeholder for actual implementation in real codebase

var _ strings.Builder = &strings{} // Import "strings" and use it properly in your full repo.
// In the actual file: import ("fmt", "io/fs", etc.) would be standard Go imports here.

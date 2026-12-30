// Package core defines the deterministic "Logos" engine for Value-Based Engineering.
// It translates engineering changes into quantifiable economic metrics (Value Forge Framework).
package core

import (
	"encoding/json"
	"fmt"
)

// ============================================================================
// 1. The Data Model: What does a piece of work represent economically?
// ============================================================================

// BusinessImpact represents the structured output of an AI audit on a Pull Request.
// This JSON structure is what we sell to enterprises and display in GitHub PRs.
type BusinessImpact struct {
	// Identity
	PullRequestID string `json:"pull_request_id"`
	Author        string `json:"author_username"` // Sanitized for privacy if needed

	// The "Cost-Centric" View (What we are moving away from)
	CostMetrics CostMetricSet `json:"cost_metrics,omitempty"`

	// The "Investment-Driven" View (The Value Forge Core)
	ValueMetrics   ValueMetricSet `json:"value_metrics"`
	RiskAssessment RiskScore      `json:"risk_assessment"`

	// Executive Summary for the non-tech reader (CFO/CEO)
	SyntheticVerdict string `json:"synthetic_verdict"` // e.g., "High ROI: Reduces latency by 20% at negligible cost."
}

// CostMetricSet defines legacy accounting metrics to track efficiency, not just output.
type CostMetricSet struct {
	EstimatedHoursToComplete  float64 `json:"estimated_hours,omitempty"`
	CodeLinesAdded            int     `json:"lines_added,omitempty"` // Legacy metric for reference only
	CyclomaticComplexityDelta int     `json:"complexity_delta,omitempty"`
}

// ValueMetricSet defines the INVESTMENT VALUE of the change. These are our "Viral Hooks".
type ValueMetricSet struct {
	// Direct Revenue Impact (if applicable to feature code)
	PredictedMRRImpactUSD float64 `json:"predicted_mrr_impact_usd,omitempty"`
	FeatureCostSavedUSD   float64 `json:"feature_cost_saved_usd"` // e.g., replacing a manual process

	// Efficiency Impact (The "Latency/Performance" value)
	LatencyReductionPct int     `json:"latency_reduction_pct"` // % reduction in p95 latency
	QPSIncreaseEstimate float64 `json:"qps_increase_estimate,omitempty"`

	// Strategic Value (Risk Reduction & Compliance)
	RiskMitigationUSD   float64 `json:"risk_mitigation_usd"`   // Cost of potential outage avoided
	DataComplianceScore int     `json:"data_compliance_score"` // 0-100 scale for GDPR/HIPAA alignment

	// The "Logos" Narrative: A concise justification of value.
	ValueNarrative string `json:"value_narrative"`
}

type RiskScore struct {
	SecurityVulnerabilityRisk int     `json:"security_vulnerability_risk,omitempty"` // 0 = None, High = Critical
	RegressionProbability     float64 `json:"regression_probability"`                // e.g., 5% chance of breaking existing logic
}

// ============================================================================
// 2. The Calculation Engine: How do we compute value? (Deterministic Logic)
// ============================================================================

// CalculateBusinessImpact performs the core valuation logic.
// NOTE: In a full MVP, this function would eventually call an LLM to generate 'ValueNarrative'.
// For now, it uses rule-based heuristics + injected metrics from your CI pipeline (Datadog/NewRelic).
func CalculateBusinessImpact(prID string, author string, rawMetrics RawCommitData) (*BusinessImpact, error) {

	impact := &BusinessImpact{
		PullRequestID: prID,
		Author:        author,

		CostMetrics: CostMetricSet{
			CodeLinesAdded:  rawMetrics.LinesChanged.Added - rawMetrics.LinesChanged.Deleted,
			ComplexityDelta: rawMetrics.ComplexityDelta,
		},

		ValueMetrics: ValueMetricSet{
			LatencyReductionPct: rawMetrics.Performance.LatencyImprovementPercent, // Heuristic from perf tests
			QPSIncreaseEstimate: float64(rawMetrics.Performance.QpsMultiplier),    // Derived from load testing data
			FeatureCostSavedUSD: calculateMonetaryValueOfTime(savedHours[float64](rawMetrics)),
			RiskMitigationUSD:   rawMetrics.Security.RiskScore * 100.0, // Example multiplier for risk $-value

			ValueNarrative: generateDeterministicVerdict(rawMetrics),
		},

		RiskAssessment: RiskScore{
			SecurityVulnerabilityRisk: rawMetrics.Security.VulnCount,
			RegressionProbability:     0.95 - (float64(rawMetrics.TestsPassed) / float64(1e3)), // Example heuristic
		},

		// Synthetic Verdict is a high-level summary string for the UI/PR comment
		SyntheticVerdict: fmt.Sprintf("Investment Grade: %s", getGrade(rawMetrics.Performance.LatencyImprovementPercent, rawMetrics.Security.VulnCount)),
	}

	return impact, nil
}

// ============================================================================
// 3. Helper Functions for the "Logos" Logic
// ============================================================================

// calculateMonetaryValueOfTime converts saved engineer hours into USD based on a dynamic rate card (Enterprise Standard: $150/hr avg).
func calculateMonetaryValueOfTime(hours float64) float64 {
	enterpriseHourlyRate := 150.0 // Adjusted dynamically per enterprise contract later in SaaS layer
	return hours * enterpriseHourlyRate
}

// generateDeterministicVerdict creates a short, punchy narrative based on the math (avoiding hallucination).
func generateDeterministicVerdict(raw RawCommitData) string {
	if raw.Performance.LatencyImprovementPercent > 20 && raw.Security.VulnCount == 0 {
		return "High-Impact: Significant latency reduction with zero security risk. Strong candidate for merge."
	} else if raw.FeatureCostSavedUSD > 5000 {
		return "Direct ROI Driver: Saves over $5k/year in operational costs immediately upon deploy."
	}

	defaultNarrative := fmt.Sprintf("Neutral-Positive Impact: Complexity delta is %d, adding %f lines. Proceed with standard review.",
		raw.ComplexityDelta, raw.LinesChanged.Added)
	return defaultNarrative
}

// getGrade assigns a "Credit Score" like label to the PR based on metrics.
func getGrade(latency int, vulns int) string {
	if latency > 15 && vulns == 0 {
		return "AAA (Investment Grade)"
	}
	if lat <= 10 && vulns < 2 {
		return "A+ (Strong Buy)"
	}
	return "B- (Review Recommended)" // Placeholder logic for MVP
}

// ============================================================================
// 4. Serialization: Preparing the Output for Viral Distribution
// ============================================================================

type RawCommitData struct {
	LinesChanged         LineDelta
	Performance          PerfMetric
	Security             SecurityAuditResult
	CyclomaticComplexity int
	TokensGenerated      int // Used to normalize value per token cost in future billing models
}

type LineDelta struct{ Added, Deleted, Net int }
type PerfMetric struct {
	LatencyImprovementPercent int
	QpsMultiplier             float64
}
type SecurityAuditResult struct{ VulnCount int }

// Ensure our output is JSON serializable for GitHub Webhooks and IDE Extensions.
var _ json.Marshaler = (*BusinessImpact)(nil)

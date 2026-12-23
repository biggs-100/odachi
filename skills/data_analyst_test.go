package skills_test

import (
	"strings"
	"testing"
)

// TestDataAnalystTakesTheRulesThatCostDecisions: the analyst's door exists, and
// its rules are the ones whose absence produces a wrong decision: the question
// before the query, the metric contract, profiling, NULL as unknown, personal
// data minimised, the answer first, and p > 0.05 read honestly (0545).
func TestDataAnalystTakesTheRulesThatCostDecisions(t *testing.T) {
	skill := mustSkill(t, "data-analyst")
	body := string(skill.Main())
	flat := strings.Join(strings.Fields(body), " ")

	assertEveryReferenceIsRouted(t, skill, body)

	for _, want := range []string{
		"The decision first, the query second",
		"A metric is a contract",
		"Profile before aggregating",
		"The grain is part of every result",
		"Missing is a mechanism, not a default",
		"An outlier is a symptom",
		"Raw data is never edited",
		"Never one number alone",
		"A pooled rate is a hypothesis",
		"A p-value is not an effect",
		"NULL is unknown, not zero",
		"Personal data is minimised before it is queried",
		"Lead with the answer",
		"A number nobody can rerun is a sentence",
		"p > 0.05",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("data-analyst does not say %q", want)
		}
	}
}

// TestDataAnalystCarriesItsDepth: the key page of each reference says what makes
// it worth reading: the traps, the rules, the numbers and the pages that decide a
// failure. Routing from the gates is pinned by
// TestDataAnalystTakesTheRulesThatCostDecisions (0545).
func TestDataAnalystCarriesItsDepth(t *testing.T) {
	skill := mustSkill(t, "data-analyst")

	want := map[string][]string{
		"references/method.md": {
			"metric contract", "MCAR", "MAR", "MNAR", "outlier",
			"garden of forking paths", "peer review", "re-run end to end",
		},
		"references/the-numbers.md": {
			"Simpson's paradox", "collider bias", "regression to the mean",
			"base-rate neglect", "Sample ratio mismatch", "p > 0.05",
			"Hernan & Robins", "NCHS", "spurious precision", "statistician",
		},
		"references/sql.md": {
			"fan-out", "NOT IN", "LEFT JOIN", "AT TIME ZONE", "HAVING",
			"HyperLogLog", "references/ethics.md", "dbt tests",
			"Investigating a number that looks wrong",
		},
		"references/communication.md": {
			"Cleveland and McGill", "proportional ink", "dual axes",
			"Okabe & Ito", "WCAG 2.2", "4.5:1", "BLUF", "Minto", "dashboards",
		},
		"references/tools.md": {
			"DuckDB", "Polars", "pandas", "SQLite", "renv", "uv.lock", "Excel",
			"naive baseline", "FAIR",
		},
		"references/ethics.md": {
			"Ley 29733", "Pseudonymisation is not anonymisation", "k-anonymity",
			"l-diversity", "complementary suppression", "ASA Ethical Guidelines",
			"DS 016-2024-JUS", "Peer review", "Dual running",
		},
		"references/the-failures.md": {
			"Join fan-out", "NOT IN", "regression to the mean", "Truncated bar axis",
			"the page that has the rule", "Complementary suppression",
		},
	}
	for path, phrases := range want {
		var content string
		for _, file := range skill.Files {
			if file.Path == path {
				content = strings.Join(strings.Fields(string(file.Content)), " ")
			}
		}
		if content == "" {
			t.Fatalf("data-analyst does not carry %s", path)
		}
		for _, phrase := range phrases {
			if !strings.Contains(strings.ToLower(content), strings.ToLower(phrase)) {
				t.Errorf("%s does not say %q", path, phrase)
			}
		}
	}
}

// TestDataAnalystAndDataAreDifferentDoors: `data` decides what is kept and for
// how long; `data-analyst` answers questions from the numbers. data-analyst points
// at both doors instead of repeating their rules (0545).
func TestDataAnalystAndDataAreDifferentDoors(t *testing.T) {
	analyst := mustSkill(t, "data-analyst")
	body := strings.Join(strings.Fields(string(analyst.Main())), " ")

	if !strings.Contains(body, "`db-craft`") {
		t.Error("data-analyst does not hand the schema and the transaction to db-craft")
	}
	if !strings.Contains(body, "`data`") {
		t.Error("data-analyst does not hand what is kept and for how long to data")
	}
}

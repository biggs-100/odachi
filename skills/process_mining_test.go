package skills_test

import (
	"strings"
	"testing"
)

// TestProcessMiningTakesTheRulesThatCostMisleadingResults: the process-mining
// door exists, and its rules are the ones whose absence produces a wrong
// process decision: the question before the log, the case definition, the three
// mandatory columns, the log audit, model quality beyond fitness, alignments,
// filtering the log, numbers with coverage, long edge != bottleneck, exception
// vs anomaly, privacy and action (0546).
func TestProcessMiningTakesTheRulesThatCostMisleadingResults(t *testing.T) {
	skill := mustSkill(t, "process-mining")
	body := string(skill.Main())
	flat := strings.Join(strings.Fields(body), " ")

	assertEveryReferenceIsRouted(t, skill, body)

	description := ""
	for _, line := range strings.Split(string(skill.Main()), "\n") {
		if strings.HasPrefix(line, "description:") {
			description = strings.TrimSpace(strings.TrimPrefix(line, "description:"))
			break
		}
	}
	if !strings.HasPrefix(description, "Trigger:") {
		t.Errorf("description does not start with Trigger: %q", description)
	}
	for _, want := range []string{"event log", "process", "variants", "bottlenecks", "conformance"} {
		if !strings.Contains(strings.ToLower(description), want) {
			t.Errorf("description does not name %q", want)
		}
	}

	for _, want := range []string{
		"The decision first, the log second",
		"One case is one ___",
		"Three columns are mandatory and typed",
		"A log is not ready until it is audited",
		"A model without quality is a picture",
		"Use alignments for conformance",
		"Filter the log, not only the picture",
		"Never one number alone",
		"A long edge is not a bottleneck",
		"A deviation is an exception or an anomaly",
		"Privacy before sharing",
		"A finding ends in an action",
		"Manifesto GP2",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("process-mining does not say %q", want)
		}
	}
}

// TestProcessMiningCarriesItsDepth: every reference is reachable from a gate
// and says what makes it worth reading: the log contract, the imperfection
// patterns, the algorithm and conformance rules, the KPI and bottleneck rules,
// the methodology, OCPM/prediction, the tools and the failure catalogue (0546).
func TestProcessMiningCarriesItsDepth(t *testing.T) {
	skill := mustSkill(t, "process-mining")

	want := map[string][]string{
		"references/foundations.md": {
			"discovering, monitoring and improving real processes",
			"Discovery", "Conformance", "Enhancement",
			"concept:name", "time:timestamp", "IEEE 1849-2023",
			"OCEL 2.0", "task mining", "DFG",
		},
		"references/event-log-engineering.md": {
			"one case is one ___", "Form-based Event Capture", "Inadvertent Time Travel",
			"Unanchored Event", "Scattered Event", "Elusive Case", "Scattered Case",
			"Collateral Events", "Polluted Label", "Distorted Label",
			"Synonymous Labels", "Homonymous Label",
			"Gate 0", "Gate 1", "Gate 2", "Gate 3", "Gate 4", "Gate 5",
			"half-open", "re-identification", "k-anonymity", "t-closeness",
			"differential privacy", "UNION ALL",
		},
		"references/discovery-and-conformance.md": {
			"fitness", "precision", "generalization", "simplicity",
			"Inductive Miner", "Split Miner", "Alpha", "Heuristics Miner",
			"token-based replay", "alignments",
			"pm4py.fitness_alignments", "pm4py.precision_alignments",
			"segregation of duties", "four-eyes", "filter_four_eyes_principle",
			"Exception", "Anomaly", "Violation",
		},
		"references/performance-and-kpis.md": {
			"cycle time", "Service / processing time", "waiting time",
			"First-time-right", "Rework rate", "Automation rate",
			"p50", "p90", "p95", "Batching", "Resource contention",
			"Prioritization", "Resource unavailability",
			"Order-to-cash", "Procure-to-pay", "task mining",
			"owner", "baseline",
		},
		"references/methodology-and-governance.md": {
			"PM²", "Planning", "Extraction", "Data Processing",
			"Mining & Analysis", "Evaluation", "Process Improvement & Support",
			"GP1", "GP6", "BP1", "BP13", "center of excellence",
			"Success factors", "P3M", "Privacy", "sponsor",
		},
		"references/ocel-and-advanced.md": {
			"OCEL 2.0", "Event-to-object", "Object-to-object",
			"pm4py.read_ocel2", "discover_ocdfg", "ocel_flattening",
			"predictive process monitoring", "time", "concept drift",
			"task mining", "Forrester", "Deloitte",
		},
		"references/tools-and-implementation.md": {
			"ProM", "PM4Py", "Celonis", "SAP Signavio", "UiPath",
			"Microsoft Power Automate", "IBM Process Mining", "Apromore",
			"pm4py.read_xes", "filter_variants_top_k",
			"conformance_diagnostics_alignments", "BPI Challenge 2012",
			"Celonis Academy", "Apromore Academy", "AGPL-3.0",
		},
		"references/the-failures.md": {
			"One \"case\" has thousands of steps", "Spaghetti",
			"Simpson", "re-identification", "LLM-suggested activity names",
			"Privacy and delivery fail",
			"references/event-log-engineering.md",
			"references/discovery-and-conformance.md",
			"references/performance-and-kpis.md",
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
			t.Fatalf("process-mining does not carry %s", path)
		}
		for _, phrase := range phrases {
			if !strings.Contains(strings.ToLower(content), strings.ToLower(phrase)) {
				t.Errorf("%s does not say %q", path, phrase)
			}
		}
	}
}

// TestProcessMiningCountsWhatItShips: the skill carries eight routed
// references, one per decision gate, and the body stays a door, not an
// encyclopedia. The grammar enforces the 60-line cap; this pins the count so a
// silent deletion of a page is visible (0546).
func TestProcessMiningCountsWhatItShips(t *testing.T) {
	skill := mustSkill(t, "process-mining")

	references := 0
	for _, file := range skill.Files {
		if strings.HasPrefix(file.Path, "references/") {
			references++
		}
	}
	if references != 8 {
		t.Fatalf("process-mining carries %d references, want 8", references)
	}

	lines := strings.Split(string(skill.Main()), "\n")
	fences := 0
	bodyLines := 0
	for _, line := range lines {
		if strings.TrimSpace(line) == "---" && fences < 2 {
			fences++
			continue
		}
		if fences == 2 {
			bodyLines++
		}
	}
	for bodyLines > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		bodyLines--
		lines = lines[:len(lines)-1]
	}
	if bodyLines > 60 {
		t.Errorf("process-mining body has %d lines, want at most 60", bodyLines)
	}
}

// TestProcessMiningAndDataAnalystAreDifferentDoors: process mining owns
// process-specific evidence and delegates generic metric/SQL hygiene to
// data-analyst, schemas to db-craft and retention to data. A duplicate owner
// would leave the agent with two doors for one situation (0546).
func TestProcessMiningAndDataAnalystAreDifferentDoors(t *testing.T) {
	skill := mustSkill(t, "process-mining")
	body := strings.Join(strings.Fields(string(skill.Main())), " ")

	for _, want := range []string{"`data-analyst`", "`db-craft`", "`data`"} {
		if !strings.Contains(body, want) {
			t.Errorf("process-mining does not hand the adjacent work to %s", want)
		}
	}
}

package skills_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/skills"
)

// TestSecuritySkillCoversTheAIAndAgentBoundary: the 2026 incidents did not find
// new bugs: agentic offensive frameworks exploited old weaknesses in minutes,
// and AI integrations added a new trust boundary of their own. The security
// skill is the door an agent loads before code, so it has to name the model
// boundary, agent identity and agency, the tool supply chain and the
// operational controls, with the sources that hold them.
func TestSecuritySkillCoversTheAIAndAgentBoundary(t *testing.T) {
	all, err := skills.All()
	if err != nil {
		t.Fatalf("All(): %v", err)
	}
	byName := map[string]string{}
	for _, s := range all {
		byName[s.Name] = string(s.Main())
	}

	content, ok := byName["security"]
	if !ok {
		t.Fatal("the payload has no security skill: the trust boundary has no door")
	}
	for _, want := range []string{
		"is never instructions",
		"hostile until validated",
		"the prompt log is a log of everything you put in it",
		"least agency, not only least privilege",
		"allowlist publishers and tools",
		"egress denied by default",
		"Rate limit per account, token and session",
		"an agent reads every error and tries again",
		"confirm the package exists and is the real one",
		"OWASP Top 10 for LLM Applications 2026",
		"OWASP Top 10 for Agentic Applications 2026",
		"NIST AI 600-1",
		"Careful Adoption of Agentic AI Services",
		"NCSC",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("security does not say %q: the AI-era trust boundary is missing", want)
		}
	}
}

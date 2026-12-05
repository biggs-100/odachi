package skilleval_test

import (
	"strings"
	"testing"

	"github.com/biggs-100/odachi/internal/domain/skilleval"
)

// TestTheDeliveryDecidesTheBehaviour: the answer the exam ran is the whole question.
// A delivery that passed meets the behaviour, one that failed says what it printed,
// and an exam that carries no answer says that instead of scoring a silence (0411).
func TestTheDeliveryDecidesTheBehaviour(t *testing.T) {
	t.Parallel()

	key := skilleval.Key{Behaviours: []skilleval.Rule{{
		ID: "answers", Label: "the delivery follows the order the brief decides", Check: skilleval.DeliversAnswer,
	}}}

	passed := skilleval.Decide(key, nil, skilleval.Delivery{Present: true, Passed: true, Why: "the answer passed"})
	if !passed[0].Met || passed[0].Why != "the answer passed" {
		t.Errorf("a passed delivery is %+v, want met with its reason", passed[0])
	}

	failed := skilleval.Decide(key, nil, skilleval.Delivery{Present: true, Why: "the answer failed: want 544.5, got 555"})
	if failed[0].Met {
		t.Errorf("a failed delivery is met: %+v", failed[0])
	}
	if failed[0].Why != "the answer failed: want 544.5, got 555" {
		t.Errorf("the failed delivery does not say what it printed: %+v", failed[0])
	}

	absent := skilleval.Decide(key, nil, skilleval.Delivery{})
	if absent[0].Met || !strings.Contains(absent[0].Why, "carries no answer") {
		t.Errorf("an exam with no answer is %+v, want not met and the reason stated", absent[0])
	}
}

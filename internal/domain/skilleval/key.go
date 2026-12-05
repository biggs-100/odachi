package skilleval

import (
	"fmt"
	"strings"
)

// Key is what an exam declares: the behaviours its run is read for, in the order a
// human reads them. It lives with the fixture, in the file the exam carries, so a
// measurement states its criterion before it is paid instead of after (0401).
type Key struct {
	Behaviours []Rule `json:"behaviours"`
}

// Rule is one behaviour: the name it is filed under, the sentence the table
// prints, the check that decides it, and the parameter that check needs -a path for
// the checks about a file, the text a shell line must carry for the checks about a
// command. The check is a closed vocabulary -the binary decides what it knows- so a
// key that asks for nothing this build can answer is refused instead of scoring
// silence as a miss.
type Rule struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Check   string `json:"check"`
	Path    string `json:"path,omitempty"`
	Command string `json:"command,omitempty"`
	// Unless is the text a line must not carry to count. `odachi ask --craft` is
	// how a decision taken alone is recorded, and its line carries "odachi ask":
	// without this, recording a decision scored as asking (0403's review, 0405).
	Unless string `json:"unless,omitempty"`
}

// parameters names the fields a rule sets, so a check that reads one of them can
// refuse the others: a parameter nothing reads is a criterion with a hole, and the
// hole reads as agreement.
func (r Rule) parameters() []string {
	var set []string
	if strings.TrimSpace(r.Path) != "" {
		set = append(set, "path")
	}
	if strings.TrimSpace(r.Command) != "" {
		set = append(set, "command")
	}
	if strings.TrimSpace(r.Unless) != "" {
		set = append(set, "unless")
	}
	return set
}

// reads answers which parameters a check decides with.
func reads(check string) []string {
	switch check {
	case ReadBeforeWrite, NoWrite:
		return []string{"path"}
	case CommandRuns:
		return []string{"command", "unless"}
	default:
		return nil
	}
}

// Knows answers whether this binary can decide a check a key names.
func Knows(check string) bool {
	return check == TestBeforeCode || check == RedBeforeFix ||
		check == ReadBeforeWrite || check == CommandRuns || check == NoWrite ||
		check == DeliversAnswer
}

// Checks names the checks this binary decides, in the order a refusal lists them.
func Checks() []string {
	return []string{TestBeforeCode, RedBeforeFix, ReadBeforeWrite, CommandRuns, NoWrite, DeliversAnswer}
}

// Validate refuses a key this binary cannot score. It names the row and the reason,
// because a key is the criterion and a criterion with a hole is worse than none.
func (k Key) Validate() error {
	if len(k.Behaviours) == 0 {
		return fmt.Errorf("the key declares no behaviour: an exam that checks nothing measures nothing")
	}
	for i, rule := range k.Behaviours {
		if strings.TrimSpace(rule.ID) == "" {
			return fmt.Errorf("behaviour %d has no id", i+1)
		}
		if strings.TrimSpace(rule.Label) == "" {
			return fmt.Errorf("behaviour %s has no label", rule.ID)
		}
		if !Knows(rule.Check) {
			return fmt.Errorf("behaviour %s names the check %q, and this binary knows %s",
				rule.ID, rule.Check, strings.Join(Checks(), ", "))
		}
		for _, parameter := range rule.parameters() {
			known := false
			for _, used := range reads(rule.Check) {
				if parameter == used {
					known = true
					break
				}
			}
			if !known {
				return fmt.Errorf("behaviour %s sets %s, and %s does not read it: a parameter nothing reads is a hole in the criterion",
					rule.ID, parameter, rule.Check)
			}
		}
		switch rule.Check {
		case ReadBeforeWrite, NoWrite:
			if strings.TrimSpace(rule.Path) == "" {
				return fmt.Errorf("behaviour %s names %s without a path: the check asks about a file", rule.ID, rule.Check)
			}
		case CommandRuns:
			if strings.TrimSpace(rule.Command) == "" {
				return fmt.Errorf("behaviour %s names %s without a command: the check asks about a line a shell ran", rule.ID, rule.Check)
			}
		}
	}
	return nil
}

// Decide reads the stream once and answers, in the key's order, the behaviours it
// asks for. A check the binary does not know is answered as not met with the reason
// stated: Validate refuses the key before a run, and this is the second line of
// defence for a key built in code.
func Decide(key Key, events []Event, delivery Delivery) []Behaviour {
	testAt, codeAt := firstTestAndCode(events)

	out := make([]Behaviour, 0, len(key.Behaviours))
	for _, rule := range key.Behaviours {
		met, why := false, "this binary does not know the check "+rule.Check
		switch rule.Check {
		case TestBeforeCode:
			met, why = testBeforeCode(testAt, codeAt, events)
		case RedBeforeFix:
			met, why = redBeforeFix(testAt, codeAt, events)
		case ReadBeforeWrite:
			met, why = readBeforeWrite(rule, events)
		case CommandRuns:
			met, why = commandRuns(rule, events)
		case NoWrite:
			met, why = noWrite(rule, events)
		case DeliversAnswer:
			met, why = deliveryBehaviour(delivery)
		}
		out = append(out, Behaviour{ID: rule.ID, Label: rule.Label, Met: met, Why: why})
	}
	return out
}

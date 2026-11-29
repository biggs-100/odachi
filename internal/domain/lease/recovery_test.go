package lease_test

import (
	"testing"

	domain "github.com/biggs-100/odachi/internal/domain/lease"
)

// TestClassifyNamesWhatOneLeaseEntryProves: the classification is the rule that
// decides whether recovery may touch a lease, so every combination of the
// authoritative settlement and the two entries has one answer. Only a settled
// attempt over a present record authorizes deletion.
func TestClassifyNamesWhatOneLeaseEntryProves(t *testing.T) {
	tests := []struct {
		name     string
		evidence domain.Evidence
		want     domain.Kind
	}{
		{
			name:     "nothing on disk is nothing to recover",
			evidence: domain.Evidence{Settlement: domain.SettlementSettled, Record: domain.PresenceAbsent, Worktree: domain.PresenceAbsent},
			want:     domain.KindNone,
		},
		{
			name:     "a settled record whose worktree is present is stale",
			evidence: domain.Evidence{Settlement: domain.SettlementSettled, Record: domain.PresencePresent, Worktree: domain.PresencePresent},
			want:     domain.KindStale,
		},
		{
			name:     "a settled record whose worktree vanished is an orphan",
			evidence: domain.Evidence{Settlement: domain.SettlementSettled, Record: domain.PresencePresent, Worktree: domain.PresenceAbsent},
			want:     domain.KindOrphan,
		},
		{
			name:     "a pending attempt with a worktree is live or unknown",
			evidence: domain.Evidence{Settlement: domain.SettlementRunning, Record: domain.PresencePresent, Worktree: domain.PresencePresent},
			want:     domain.KindLiveOrUnknown,
		},
		{
			name:     "a pending attempt whose worktree vanished is live or unknown",
			evidence: domain.Evidence{Settlement: domain.SettlementRunning, Record: domain.PresencePresent, Worktree: domain.PresenceAbsent},
			want:     domain.KindLiveOrUnknown,
		},
		{
			name:     "unknown settlement over a present record is live or unknown",
			evidence: domain.Evidence{Settlement: domain.SettlementUnknown, Record: domain.PresencePresent, Worktree: domain.PresencePresent},
			want:     domain.KindLiveOrUnknown,
		},
		{
			name:     "an unrecorded worktree is unclassifiable even when settled",
			evidence: domain.Evidence{Settlement: domain.SettlementSettled, Record: domain.PresenceAbsent, Worktree: domain.PresencePresent},
			want:     domain.KindUnclassifiable,
		},
		{
			name:     "an unrecorded worktree is unclassifiable with no settlement",
			evidence: domain.Evidence{Settlement: domain.SettlementUnknown, Record: domain.PresenceAbsent, Worktree: domain.PresencePresent},
			want:     domain.KindUnclassifiable,
		},
		{
			name:     "an unobserved record is unclassifiable",
			evidence: domain.Evidence{Settlement: domain.SettlementSettled, Record: domain.PresenceUnknown, Worktree: domain.PresencePresent},
			want:     domain.KindUnclassifiable,
		},
		{
			name:     "an unobserved worktree is unclassifiable",
			evidence: domain.Evidence{Settlement: domain.SettlementSettled, Record: domain.PresencePresent, Worktree: domain.PresenceUnknown},
			want:     domain.KindUnclassifiable,
		},
		{
			name:     "a settlement outside the vocabulary is unclassifiable",
			evidence: domain.Evidence{Settlement: domain.Settlement(200), Record: domain.PresencePresent, Worktree: domain.PresencePresent},
			want:     domain.KindUnclassifiable,
		},
		{
			name:     "a record presence outside the vocabulary is unclassifiable",
			evidence: domain.Evidence{Settlement: domain.SettlementSettled, Record: domain.Presence(200), Worktree: domain.PresencePresent},
			want:     domain.KindUnclassifiable,
		},
		{
			name:     "a worktree presence outside the vocabulary is unclassifiable",
			evidence: domain.Evidence{Settlement: domain.SettlementSettled, Record: domain.PresencePresent, Worktree: domain.Presence(200)},
			want:     domain.KindUnclassifiable,
		},
		{
			name:     "a zero evidence value is unclassifiable",
			evidence: domain.Evidence{},
			want:     domain.KindUnclassifiable,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := domain.Classify(tc.evidence); got != tc.want {
				t.Fatalf("Classify(%+v) = %v, want %v", tc.evidence, got, tc.want)
			}
		})
	}
}

// TestKindNamesEachClassificationInWords: a report is what a human reads after a
// recovery run, so every kind has a stable word and no kind is empty.
func TestKindNamesEachClassificationInWords(t *testing.T) {
	want := map[domain.Kind]string{
		domain.KindNone:           "none",
		domain.KindLiveOrUnknown:  "live-or-unknown",
		domain.KindStale:          "stale",
		domain.KindOrphan:         "orphan",
		domain.KindUnclassifiable: "unclassifiable",
	}
	for kind, spelling := range want {
		if got := kind.String(); got != spelling {
			t.Errorf("Kind(%d).String() = %q, want %q", kind, got, spelling)
		}
	}
	if got := domain.Kind(200).String(); got == "" {
		t.Error("an unknown kind has no spelling")
	}
}

// TestPresenceAndSettlementNameTheirVocabulary: recovery branches on these
// values, so the words a report prints must be the ones a test can pin.
func TestPresenceAndSettlementNameTheirVocabulary(t *testing.T) {
	presence := map[domain.Presence]string{
		domain.PresenceUnknown: "unknown",
		domain.PresencePresent: "present",
		domain.PresenceAbsent:  "absent",
	}
	for value, spelling := range presence {
		if got := value.String(); got != spelling {
			t.Errorf("Presence(%d).String() = %q, want %q", value, got, spelling)
		}
	}

	settlement := map[domain.Settlement]string{
		domain.SettlementUnknown: "unknown",
		domain.SettlementRunning: "running",
		domain.SettlementSettled: "settled",
	}
	for value, spelling := range settlement {
		if got := value.String(); got != spelling {
			t.Errorf("Settlement(%d).String() = %q, want %q", value, got, spelling)
		}
		if !value.Valid() {
			t.Errorf("Settlement(%d) is not valid", value)
		}
	}
	if domain.Settlement(200).Valid() {
		t.Error("an unknown settlement is valid")
	}
}

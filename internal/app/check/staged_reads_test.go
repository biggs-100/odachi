package check_test

import (
	"testing"

	"github.com/biggs-100/odachi/internal/app/check"
)

// TestTheMessageLaneAsksForTheStagedDocumentsOnce: the commit-msg hook reads
// every artifact of the commit before git has one. Each read used to be its own
// git process -two hundred task documents, two hundred rebuilds of the staged
// tree, three and a half minutes per commit- and a listing now answers with its
// documents in the same question (0377).
func TestTheMessageLaneAsksForTheStagedDocumentsOnce(t *testing.T) {
	files := withMessage(readyFiles(), "open the feature\n")
	git := &fakeGit{
		tree:    currentTree,
		changed: []string{"internal/app/check/check.go"},
		blobs:   map[string]string{"internal/app/check/check.go": checkBlob},
	}

	run(t, files, git, check.Options{ReviewMode: true, Message: commitMessage})

	if git.stagedBatchCalls == 0 {
		t.Error("the staged document was read one path at a time: no batched question was asked")
	}
	// The artifacts outside a listed directory -the brief, the fence, the profile-
	// are still one question each; the documents of the task list are not.
	if git.stagedFileCalls > 5 {
		t.Errorf("the message lane read %d staged paths one by one, want the listing's batch to answer them", git.stagedFileCalls)
	}
}

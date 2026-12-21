package review

import (
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/biggs-100/odachi/internal/domain/coverage"
	domain "github.com/biggs-100/odachi/internal/domain/review"
	"github.com/biggs-100/odachi/internal/domain/store"
)

// This file runs the deterministic tools the project declared in odd/review.toml,
// once per review, before any lens reads the candidate.
//
// The tools are the project's, never odachi's: a linter whose ruleset nobody chose
// is a stream of rows nobody agreed to pay for, and this binary does not know what
// language it is standing in. A project that declares none pays nothing and reads
// the prompt it always read.
//
// The declaration travels with the repository and the agreement to execute it does
// not: a cloned review.toml must not be able to run anything on the machine that
// cloned it. `odachi review checks approve` writes that agreement once, in the
// clone's store, about the exact list that is declared; a list that changes is a
// list nobody approved and the review runs none until the human says so again.

// approvalFiles is the smallest port the approval needs: whether the record is
// there and, when it is, what it says. Both the review's Files and the switch's
// ModeFiles answer it.
type approvalFiles interface {
	Exists(path string) (bool, error)
	Read(path string) ([]byte, error)
}

// plural is the word for a count: one check, two checks.
func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// CheckOptions is what the two small verbs need: the project, its store, and -for
// the approval- who agreed and when.
type CheckOptions struct {
	Dir   string
	Store string
	By    string
	Now   time.Time
}

// Approve records this clone's agreement to run the tools the project declares. It
// refuses a project that declares none (nothing to approve) and a list the domain
// refuses (a tool the review could not run).
func Approve(opts CheckOptions, files ModeFiles, codec ModeCodec) Result {
	if strings.TrimSpace(opts.Store) == "" {
		return blocked("this folder has no clone store, so there is nowhere to record the approval: run odachi review inside a git repository")
	}

	config, problem := projectChecks(opts.Dir, files, codec)
	if problem != nil {
		return *problem
	}
	if len(config.Checks) == 0 {
		return blocked("odd/review.toml declares no checks: there is nothing to approve, and a project that declares none runs none")
	}
	if strings.TrimSpace(opts.By) == "" {
		return blocked("the approval does not say who agreed: run it from the clone that holds your account")
	}

	when := opts.Now
	if when.IsZero() {
		when = time.Now()
	}
	approval := domain.NewCheckApproval(config.Checks, opts.By, when.UTC().Format(time.RFC3339))

	path := filepath.Join(opts.Store, store.Checks)
	if err := files.Write(path, domain.RenderCheckApproval(approval)); err != nil {
		return blocked(fmt.Sprintf("could not write %s: %s", filepath.ToSlash(store.Checks), oneLine(err.Error())))
	}

	names := make([]string, 0, len(config.Checks))
	for _, check := range config.Checks {
		names = append(names, check.Name)
	}
	return Result{
		Code: CodeOK,
		Message: fmt.Sprintf("approved %d %s in this clone: %s; the next review runs them before any lens",
			len(names), plural(len(names), "check", "checks"), strings.Join(names, ", ")),
	}
}

// CheckStatus answers what the project declared and whether this clone agreed to
// run it, without running anything.
func CheckStatus(opts CheckOptions, files ModeFiles, codec ModeCodec) Result {
	config, problem := projectChecks(opts.Dir, files, codec)
	if problem != nil {
		return *problem
	}
	if len(config.Checks) == 0 {
		return Result{
			Code:    CodeOK,
			Message: "odd/review.toml declares no checks: this review runs no tools before the lenses",
		}
	}

	lines := make([]string, 0, len(config.Checks)+2)
	for _, check := range config.Checks {
		lines = append(lines, fmt.Sprintf("%s · %s · %s", check.Name, check.Severity, check.Command))
	}

	approval, exists, problem := readApproval(opts.Store, files)
	if problem != nil {
		return *problem
	}
	header := "not approved:"
	switch {
	case exists && approval.Covers(config.Checks):
		header = fmt.Sprintf("approved: %d %s on %s, by %s",
			len(config.Checks), plural(len(config.Checks), "check", "checks"), approval.At, approval.By)
	case exists:
		header = "not approved: this clone approved a different list"
	}
	if !exists || !approval.Covers(config.Checks) {
		lines = append([]string{header}, lines...)
		lines = append(lines, "odachi review checks approve")
	} else {
		lines = append([]string{header, "the review runs them before any lens"}, lines...)
	}
	return Result{Code: CodeOK, Message: header, Lines: lines}
}

// projectChecks is the declared list of this project, read through the same codec
// the review uses: a file the verb cannot read blocks with its path, never as
// "no tools declared".
func projectChecks(dir string, files ModeFiles, codec ModeCodec) (domain.ProjectConfig, *Result) {
	config, err := Config(dir, files, codec)
	if err != nil {
		problem := blocked(oneLine(err.Error()))
		return domain.ProjectConfig{}, &problem
	}
	return config, nil
}

// readApproval reads the clone's agreement. A record that cannot be read blocks
// instead of reading as absence: a clone that believes its tools run while they do
// not is the failure this file exists to prevent.
func readApproval(storeRoot string, files approvalFiles) (domain.CheckApproval, bool, *Result) {
	if strings.TrimSpace(storeRoot) == "" {
		return domain.CheckApproval{}, false, nil
	}

	path := filepath.Join(storeRoot, store.Checks)
	exists, err := files.Exists(path)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not check %s: %s", filepath.ToSlash(store.Checks), oneLine(err.Error())))
		return domain.CheckApproval{}, false, &problem
	}
	if !exists {
		return domain.CheckApproval{}, false, nil
	}

	data, err := files.Read(path)
	if err != nil {
		problem := blocked(fmt.Sprintf("could not read %s: %s", filepath.ToSlash(store.Checks), oneLine(err.Error())))
		return domain.CheckApproval{}, false, &problem
	}

	approval, err := domain.ParseCheckApproval(data)
	if err != nil {
		problem := blocked(oneLine(err.Error()) + "; remove " + filepath.ToSlash(store.Checks) + " and approve the list again")
		return domain.CheckApproval{}, false, &problem
	}
	return approval, true, nil
}

// ranChecks runs every declared check on the candidate and answers what each one
// said, plus the reason nothing ran when nothing did. It runs once per invocation:
// the prompt of every model group and every part of a split candidate reads this
// same value, because a tool that ran twice could answer twice.
//
// The answer is never a refusal. A tool that exits non-zero, times out or cannot
// start is a row the verdict carries; blocking the run would let one broken
// command hide everything the other tools said.
func (r *runner) ranChecks() ([]domain.CheckResult, string, *Result) {
	if r.ran != nil {
		return *r.ran, r.off, nil
	}

	timeout, err := domain.NormalizeCheckTimeout(r.opts.CheckTimeout)
	if err != nil {
		problem := blocked(oneLine(err.Error()) + "; fix odd/review.toml and run odachi review again")
		return nil, "", &problem
	}

	results := make([]domain.CheckResult, 0, len(r.opts.Checks))
	if len(r.opts.Checks) > 0 {
		approval, exists, problem := readApproval(r.opts.Store, r.files)
		if problem != nil {
			return nil, "", problem
		}
		if !exists || !approval.Covers(r.opts.Checks) {
			// Nothing runs, and every declaration becomes a blocked result. The
			// prompt explains the skip and the verdict carries one causal row per
			// tool, so a clean reviewer answer cannot erase missing evidence.
			r.off = offReason(len(r.opts.Checks), exists)
			for _, check := range r.opts.Checks {
				results = append(results, noRunResult(check, domain.CheckBlocked, r.off))
			}
			r.ran = &results
			return results, r.off, nil
		}
		dir, run, note := r.dirForChecks()
		if note != "" {
			// No frozen candidate, no run: every declaration becomes a
			// broken row that says why, never a pass measured live.
			for _, check := range r.opts.Checks {
				results = append(results, noRunResult(check, domain.CheckBroken, note))
			}
		} else {
			diff := ""
			if r.work != nil {
				diff = r.work.diff
			}
			for _, check := range r.opts.Checks {
				results = append(results, r.runCheck(dir, check, timeout, diff))
			}
		}
		if run != "" {
			// The checks' own freeze dies with the checks: it was made only
			// to measure in, and no prompt of this lane names it. A cleanup
			// that fails is named by Run, like the exec lanes name theirs.
			if err := r.git.Discard(run); err != nil {
				r.checksStayed = discardLeftover(run, err)
			}
		}
	}

	r.ran = &results
	return results, r.off, nil
}

// offReason is why the declared tools did not run: either this clone never agreed
// to them, or it agreed to a list the project has changed since.
func offReason(declared int, approved bool) string {
	if approved {
		return fmt.Sprintf("changed approval: the project declares %d %s and this clone approved a different list: run `odachi review checks approve` to run them",
			declared, plural(declared, "check", "checks"))
	}
	return fmt.Sprintf("missing approval: the project declares %d %s and this clone has not approved them: run `odachi review checks approve` to run them",
		declared, plural(declared, "check", "checks"))
}

// noRunResult is the one row a declaration earns when its tool did not run
// -the clone never approved it, or no candidate could be frozen for it-: the
// declared name, command, severity and remedy with the status and the reason
// that stopped it. One builder, so a field added to a no-run row reaches both
// branches or neither.
func noRunResult(check domain.Check, status domain.CheckStatus, note string) domain.CheckResult {
	return domain.CheckResult{
		Name:     check.Name,
		Command:  check.Command,
		Severity: check.Severity,
		Remedy:   check.Remedy,
		Status:   status,
		Note:     note,
	}
}

// dirForChecks is the directory the declared tools run in: a candidate frozen
// for the checks alone, on every lane. Never the lane's own frozen candidate -
// the exec lane measured that one's digest before paying its reviewer and
// re-verifies it after, so a check writing in its working directory would move
// the very bytes the verdict seals- and never the live project directory, where
// a pass proves nothing about the tree the verdict names. A freeze that cannot
// be made answers a note instead, and every check becomes the honest row that
// note speaks. The run behind the freeze is the second answer, for the caller
// to discard when the checks end.
func (r *runner) dirForChecks() (string, string, string) {
	tree := ""
	if r.work != nil {
		tree = r.work.tree
	}
	if strings.TrimSpace(tree) == "" {
		work, problem := r.worktree()
		if problem != nil {
			return "", "", "could not freeze the candidate for the declared checks: " + oneLine(problem.Message)
		}
		tree = work.tree
	}
	if strings.TrimSpace(tree) == "" {
		return "", "", "could not freeze the candidate for the declared checks: the candidate tree is missing"
	}

	run, frozen, err := r.git.ArchiveScratch(r.opts.Dir, tree)
	if err != nil {
		return "", "", "could not freeze the candidate for the declared checks: " + oneLine(err.Error())
	}
	if strings.TrimSpace(frozen) == "" {
		return "", run, "could not freeze the candidate for the declared checks: the freeze named no candidate directory"
	}
	return frozen, run, ""
}

// runCheck runs one tool in the frozen candidate dirForChecks named and turns
// its ending into a status. The command runs against exactly the bytes the
// tree hash describes, never the live worktree and never the reviewer lane's
// candidate: what a tool writes while it runs lands in the checks' own copy
// and is discarded with it, and the verdict is filed under the tree read
// before it.
//
// probeShell is the optional probe-runner capability; fakes that only know Run
// keep working through the fallback.
type probeShell interface {
	RunProbe(dir, command string, timeoutSeconds int, firstOutput, idle time.Duration, receiptPath string) (stdout, stderr string, exitCode int, timedOut bool, err error)
}

func (r *runner) runCheck(dir string, check domain.Check, timeout int, diff string) domain.CheckResult {
	result := domain.CheckResult{Name: check.Name, Command: check.Command, Severity: check.Severity, Remedy: check.Remedy}

	receiptName := strings.NewReplacer("/", "-", "\\", "-", " ", "-").Replace(check.Name) + ".json"
	receiptPath := filepath.Join(filepath.Dir(dir), "probes", receiptName)
	var stdout, stderr string
	var exitCode int
	var timedOut bool
	var err error
	if probe, ok := r.shell.(probeShell); ok {
		stdout, stderr, exitCode, timedOut, err = probe.RunProbe(dir, check.Command, timeout, 2*time.Minute, 2*time.Minute, receiptPath)
	} else {
		stdout, stderr, exitCode, timedOut, err = r.shell.Run(dir, check.Command, timeout)
	}
	result.Exit = exitCode

	switch {
	case err != nil:
		// The command did not start: a tool nobody installed, or a shell that
		// refused the line. It is a row, and the note says which of the two.
		result.Status = domain.CheckBroken
		result.Note = oneLine(err.Error())
	case timedOut:
		result.Status = domain.CheckTimedOut
		result.Note = fmt.Sprintf("stopped after %d s", timeout)
	case exitCode != 0:
		result.Status = domain.CheckFailed
	default:
		result.Status = domain.CheckPassed
	}

	// The coverage reading is the second half of a row that declared it: only
	// a command that exited zero wrote a profile worth reading, and a floor
	// nobody can measure fails the row instead of passing it.
	if result.Status == domain.CheckPassed {
		r.measureCoverage(&result, dir, check, diff)
	}

	result.Output = domain.ClipCheckOutput(joinOutput(stdout, stderr))
	return result
}

// measureCoverage reads the profile a passed command wrote and turns it into a
// row when the changed lines it instruments fall under the declared floor. A
// missing or unreadable profile is incomplete evidence -the check ran, the
// measurement did not-, so it becomes CheckBroken and the verdict promotes it.
func (r *runner) measureCoverage(result *domain.CheckResult, dir string, check domain.Check, diff string) {
	if strings.TrimSpace(check.Coverage) == "" || check.Floor <= 0 {
		return
	}

	data, err := r.files.Read(filepath.Join(dir, check.Coverage))
	if err != nil {
		result.Status = domain.CheckBroken
		result.Note = fmt.Sprintf("could not read the coverage profile %s for the check %s (%s): %s",
			check.Coverage, check.Name, check.Command, oneLine(err.Error()))
		return
	}
	profile, err := coverage.Parse(data)
	if err != nil {
		result.Status = domain.CheckBroken
		result.Note = fmt.Sprintf("could not read the coverage profile %s for the check %s (%s): %s",
			check.Coverage, check.Name, check.Command, oneLine(err.Error()))
		return
	}

	measured := coverage.Measure(profile, coverage.ParseDiff(diff))
	if measured.Percent() >= float64(check.Floor) {
		return
	}
	result.Status = domain.CheckUnderCoverage
	result.Note = fmt.Sprintf("changed lines covered %.1f%% (%d of %d executable), below the floor of %d%%: uncovered %s",
		measured.Percent(), measured.Covered, measured.Executable, check.Floor, uncoveredLines(measured.Uncovered, 5))
}

// uncoveredLines names up to max uncovered places, and says how many it left
// out: a row that silently stopped at five would read as five defects.
func uncoveredLines(lines []coverage.Position, max int) string {
	shown := lines
	if len(shown) > max {
		shown = shown[:max]
	}
	places := make([]string, 0, len(shown))
	for _, place := range shown {
		places = append(places, fmt.Sprintf("%s:%d", place.File, place.Line))
	}
	if rest := len(lines) - len(shown); rest > 0 {
		places = append(places, fmt.Sprintf("and %d more", rest))
	}
	return strings.Join(places, ", ")
}

// joinOutput is what the tool printed, in the order a reader expects it: its
// answer and then its complaints. A failing tool usually says why on stderr, and
// dropping either half would hide the line the human needs.
func joinOutput(stdout, stderr string) string {
	out := strings.TrimRight(stdout, "\n")
	said := strings.TrimRight(stderr, "\n")
	switch {
	case out == "":
		return said
	case said == "":
		return out
	}
	return out + "\n" + said
}

// checkFindings is what the tools said, as the rows the verdict carries: one per
// failing check. A completed measurement keeps the severity the project declared.
// A blocked, broken, timed-out, unknown or future incomplete state files a
// synthetic BLOCKER instead of disappearing or asking a low severity to approve
// missing evidence.
//
// The row is the reviewer's peer, not its pupil: it blocks by the same rule, and a
// person dismisses it with a reason like any other.
func (r *runner) checkFindings() ([]domain.Finding, *Result) {
	results, _, problem := r.ranChecks()
	if problem != nil {
		return nil, problem
	}

	rows := make([]domain.Finding, 0, len(results))
	for _, result := range results {
		if !result.Failed() {
			continue
		}
		severity := result.Severity
		if !result.Status.Measured() {
			// Incomplete evidence is not a low-severity tool result. Use the
			// existing BLOCKER row instead of extending verdict JSON with an
			// execution marker older binaries cannot read.
			severity = domain.Blocker
		}
		rows = append(rows, domain.Finding{
			Check:    result.Name,
			Severity: severity,
			// A deterministic row is causal: a measured failure describes this
			// candidate, and incomplete evidence is missing knowledge about it.
			Causal:   true,
			Evidence: domain.EvidenceCited,
			Why:      checkWhy(result),
		})
	}
	return rows, nil
}

// checkWhy is the row's evidence: how the tool ended and what it said. The first
// line stands alone so a person reading the verdict sees the reason before the
// noise. An incomplete measurement names the tool, status and declared severity,
// and says why no complete result exists.
func checkWhy(result domain.CheckResult) string {
	var out strings.Builder
	switch result.Status {
	case domain.CheckFailed:
		fmt.Fprintf(&out, "the check %s exited %d", result.Name, result.Exit)
	case domain.CheckUnderCoverage:
		out.WriteString("the check " + result.Name + " passed but its changed lines fell under the coverage floor")
		if result.Note != "" {
			out.WriteString(": " + result.Note)
		}
	case domain.CheckTimedOut:
		out.WriteString("the check " + result.Name + " was stopped by the ceiling")
		if result.Note != "" {
			out.WriteString(" (" + result.Note + ")")
		}
	case domain.CheckBlocked:
		out.WriteString("the check " + result.Name + " did not run")
		if result.Note != "" {
			out.WriteString(": " + result.Note)
		}
	case domain.CheckBroken:
		out.WriteString("the check " + result.Name + " could not run")
		if result.Note != "" {
			out.WriteString(": " + result.Note)
		}
	default:
		out.WriteString("the check " + result.Name + " reported an unknown state")
		if result.Note != "" {
			out.WriteString(": " + result.Note)
		}
	}
	if !result.Status.Measured() {
		status := oneLine(string(result.Status))
		if strings.TrimSpace(status) == "" {
			status = "unknown"
		}
		fmt.Fprintf(&out, "; status %s; declared severity %s; measurement did not complete", status, result.Severity)
	}
	if output := strings.TrimSpace(result.Output); output != "" {
		out.WriteString("\n" + output)
	}
	return out.String()
}

// withoutReviewerCheckRows reserves check rows for deterministic tool evidence.
// A reviewer may describe a tool's failure in prose, but it cannot forge the
// tool's identity, severity, causal status or dismissal in reviewer JSON. A claim
// that names a check the tool measured as passed, or one this run never ran, is
// refused before this runs: it is a claim about a command, and only a measurement
// can stand behind it.
func withoutReviewerCheckRows(findings []domain.Finding) []domain.Finding {
	return slices.DeleteFunc(slices.Clone(findings), func(finding domain.Finding) bool { return strings.TrimSpace(finding.Check) != "" })
}

// The vocabulary that used to recognize a claim about a command is retired: a
// claim is a "check:<name>" reference now, and the tool measures it instead of
// reading English.

// errCandidateUnreadable marks a proof the tool could not check: the reference may
// be right and the tree unreadable, and that is the human's repair, not the
// reviewer's.
var errCandidateUnreadable = errors.New("the candidate tree could not be read")

// measurementIndex is the two maps every check claim is judged against. The per-lens
// door and the store door must answer the same way about the same bytes, so the
// normalization that decides "the same check" lives here once.
func measurementIndex(declared []domain.Check, results []domain.CheckResult) (map[string]string, map[string]domain.CheckResult) {
	commands := make(map[string]string, len(declared))
	for _, check := range declared {
		commands[strings.ToLower(strings.TrimSpace(check.Name))] = check.Command
	}
	measured := make(map[string]domain.CheckResult, len(results))
	for _, result := range results {
		measured[strings.ToLower(strings.TrimSpace(result.Name))] = result
	}
	return commands, measured
}

// measuredRow is the one rule for a claim about a command, shared by the row a
// reviewer writes in "check" and the reference it writes in "proof": the row must
// exist, must have completed a measurement, and that measurement must be a
// failure. A row that passed contradicts the claim, and a row that did not run
// measured nothing.
func measuredRow(label string, name string, declared map[string]string, measured map[string]domain.CheckResult) error {
	key := strings.ToLower(strings.TrimSpace(name))
	result, ran := measured[key]
	if !ran {
		return fmt.Errorf("%s names the check %q; this review did not run a check with that name: only a measurement can stand behind a claim about a command", label, strings.TrimSpace(name))
	}
	if !result.Status.Measured() {
		return fmt.Errorf("%s names the check %s; this review did not complete a measurement for it (%s): a reference needs a row that ran and failed", label, result.Name, string(result.Status))
	}
	if result.Status == domain.CheckPassed {
		return fmt.Errorf("%s names the check %s; this review measured it as passed (%s): a claim the measurement contradicts is not a finding", label, result.Name, declared[key])
	}
	return nil
}

// reviewerProof refuses a claim nobody can check. A blocking finding owes at
// least one reference: "check:<name>" must be a row this review measured as
// failed, and "path:line" must name a line a reader can open. The reference is the
// only way to say "a command failed", so prose is no longer scanned for it.
func reviewerProof(findings []domain.Finding, changed []string, exists func(string) (bool, error), declared []domain.Check, results []domain.CheckResult) error {
	commands, measured := measurementIndex(declared, results)

	candidate := make(map[string]bool, len(changed))
	for _, path := range changed {
		candidate[normalizeProofPath(path)] = true
	}
	inTree := func(p string) (bool, error) {
		normalized := normalizeProofPath(p)
		if normalized == "" || path.IsAbs(normalized) || normalized == ".." || strings.HasPrefix(normalized, "../") {
			return false, nil
		}
		if candidate[normalized] {
			return true, nil
		}
		return exists(normalized)
	}

	for i, finding := range findings {
		blocking := finding.Blocks()
		proof := make([]string, 0, len(finding.Proof))
		for _, ref := range finding.Proof {
			trimmed := strings.TrimSpace(ref)
			// A reference that says nothing is not a reference: the markers below
			// are what a reviewer writes when it has no evidence and still wants
			// the row to look backed. They are refused by name, with the finding,
			// instead of being dropped into "no proof" or read as a path.
			if placeholderProof(trimmed) {
				return fmt.Errorf("finding %d (%s) stands on %q, which is a placeholder and not a proof: name the candidate line as \"path:line\", or the measured row as \"check:<name>\"",
					i+1, findingLabel(finding), trimmed)
			}
			proof = append(proof, trimmed)
		}
		if blocking && len(proof) == 0 && strings.TrimSpace(finding.Check) == "" {
			return fmt.Errorf("finding %d (%s) requests changes with no proof: name the candidate line as \"path:line\", or the measured row as \"check:<name>\"",
				i+1, findingLabel(finding))
		}
		for _, ref := range proof {
			if name, ok := strings.CutPrefix(ref, "check:"); ok {
				if err := measuredRow(fmt.Sprintf("finding %d (%s)", i+1, findingLabel(finding)), name, commands, measured); err != nil {
					return err
				}
				continue
			}
			if path, line, ok := strings.Cut(ref, ":"); ok {
				if number, err := strconv.Atoi(strings.TrimSpace(line)); err == nil && number > 0 {
					inside, problem := inTree(path)
					if problem != nil {
						return problem
					}
					if !inside {
						return fmt.Errorf("finding %d (%s) stands on %q; this candidate tree has no such path: a proof cites the candidate",
							i+1, findingLabel(finding), ref)
					}
					continue
				}
			}
			return fmt.Errorf("finding %d (%s) stands on %q; a proof is \"path:line\" of the candidate or \"check:<name>\" of a measured row",
				i+1, findingLabel(finding), ref)
		}
	}
	return nil
}

// normalizeProofPath compares a reference with the candidate's own paths: a
// leading "./" and a backslash are how a person writes the same file twice.
func normalizeProofPath(path string) string {
	trimmed := strings.TrimPrefix(strings.TrimSpace(path), "./")
	return filepath.ToSlash(trimmed)
}

// placeholderProof reports whether a proof reference is filler rather than
// evidence: the empty string, and the words a reviewer writes when it has
// nothing to cite. The comparison is trimmed and case-insensitive because "N/A"
// and " none " are the same admission. The set is closed on purpose: a word not
// here is judged by the reference rule that follows, never silently accepted.
func placeholderProof(ref string) bool {
	switch strings.ToLower(strings.TrimSpace(ref)) {
	case "", "n/a", "none", "todo", "pass", "placeholder":
		return true
	}
	return false
}

// reviewerAdmission refuses the reviewer rows that make a claim a capture cannot
// back, before any of them reaches the store. It is the semantic half of the
// strict admission: Parse decided the shape, and this decides that the meaning
// the shape carries is complete.
//
// A severity that can block declares its evidence class: empty reads as argued
// at use time, and a high row that never chose is the default doing the
// reviewer's work. A tool row is skipped, because its severity is what the
// measurement said, not the reviewer's claim, and a dismissed row is retired,
// not a live claim.
func reviewerAdmission(findings []domain.Finding) error {
	for i, finding := range findings {
		if strings.TrimSpace(finding.Check) != "" {
			continue
		}
		if domain.IsDismissed(finding) {
			continue
		}
		if finding.Severity.Blocks() && strings.TrimSpace(finding.Evidence) == "" {
			return fmt.Errorf("finding %d (%s) is %s and does not declare its evidence class: write \"evidence\": %q when you quoted the diff line, or %q when you reasoned without one",
				i+1, findingLabel(finding), finding.Severity, domain.EvidenceCited, domain.EvidenceArgued)
		}
	}
	return nil
}

// lensNeedsAdmission reports whether any row claims a lens this answer was not
// asked to judge: the only case that reads the store again, since the answer
// alone decides it.
func lensNeedsAdmission(findings []domain.Finding, asked []string) bool {
	if len(asked) == 0 {
		return false
	}
	for _, finding := range findings {
		if strings.TrimSpace(finding.Check) != "" {
			continue
		}
		lens := strings.TrimSpace(finding.Lens)
		if lens != "" && !containsLens(asked, lens) {
			return true
		}
	}
	return false
}

// lensAdmission refuses a finding that names a lens this answer was not asked
// to judge. The lens is the prefix that says who emitted the row, and asked is
// the prompt's own set: membership, never position, so selection order decides
// nothing. An empty lens is not a mismatch - the store stamps it elsewhere.
//
// stored is the exception, and it is what keeps 0500 intact: a successor row
// that re-raises a row the store already holds may switch lens in carry, and
// the identity machinery there decides whether it travels or stands - not this
// rule. A row at a place the store never judged is a claim about a lens that
// never ran, and is refused naming the claimed lens and the asked set.
func lensAdmission(findings []domain.Finding, asked []string, stored []domain.Finding) error {
	if len(asked) == 0 {
		return nil
	}
	for i, finding := range findings {
		if strings.TrimSpace(finding.Check) != "" {
			continue
		}
		lens := strings.TrimSpace(finding.Lens)
		if lens == "" || containsLens(asked, lens) || reRaisesStored(stored, finding) {
			continue
		}
		return fmt.Errorf("finding %d (%s) says lens %q; this answer was asked to judge %s: a finding is attributed to the lens that judged it, not to another",
			i+1, findingLabel(finding), lens, strings.Join(asked, ", "))
	}
	return nil
}

// reRaisesStored reports whether a fresh row is about a place the store already
// judged: the same canonical path and line, or the same path and tool for a
// pathless check row. It is deliberately coarse - it only decides whether the
// lens rule stays out of the row, and the successor identity is the strict judge
// of whether the two rows are the same defect.
func reRaisesStored(stored []domain.Finding, fresh domain.Finding) bool {
	path := canonicalRowPath(fresh.Path)
	for _, row := range stored {
		if canonicalRowPath(row.Path) != path {
			continue
		}
		if fresh.Line > 0 && row.Line == fresh.Line {
			return true
		}
		if fresh.Line == 0 && strings.TrimSpace(fresh.Check) != "" &&
			strings.EqualFold(strings.TrimSpace(row.Check), strings.TrimSpace(fresh.Check)) {
			return true
		}
	}
	return false
}

// findingLabel names a finding in a refusal without making a person guess which
// row it is: the check's name when the tool filed it, the path when a reviewer did.
func findingLabel(finding domain.Finding) string {
	if name := strings.TrimSpace(finding.Check); name != "" {
		return "check " + name
	}
	if path := strings.TrimSpace(finding.Path); path != "" {
		return path
	}
	return "no path"
}

// reviewerCheckClaims refuses an answer that attributes a failure to a check this
// review did not measure as failing. The row belongs to the tool, and dropping a
// false one in silence left an approved verdict behind a claim nobody could back:
// the reviewer's word is not a measurement, and a name this run did not run has no
// exit code to point at.
func reviewerCheckClaims(findings []domain.Finding, declared []domain.Check, results []domain.CheckResult) error {
	commands, measured := measurementIndex(declared, results)

	for i, finding := range findings {
		name := strings.TrimSpace(finding.Check)
		if name == "" {
			continue
		}
		if err := measuredRow(fmt.Sprintf("finding %d (%s)", i+1, findingLabel(finding)), name, commands, measured); err != nil {
			return err
		}
	}
	return nil
}

// sanitizeCheckFinding removes dismissal authority from verdict bytes. Only the
// current tree's human sidecar, applied by authoritativeCheckRows, may retire it.
func sanitizeCheckFinding(finding domain.Finding) domain.Finding {
	finding.Status, finding.Reason, finding.Fingerprint = "", "", ""
	return finding
}

// authoritativeCheckRows is the single dismissal authority for deterministic
// checks. It strips verdict-sourced dismissals from every ingress, then applies
// only the sidecar belonging to tree. Predecessor sidecars never travel with a row.
func (r *runner) authoritativeCheckRows(tree string, findings, rows []domain.Finding) ([]domain.Finding, []domain.Finding, string) {
	retired, note := r.dismissedRows(tree)
	return domain.EffectiveCheckFindings(findings, retired), domain.EffectiveCheckFindings(rows, retired), note
}

// effectiveStoredVerdict is the read-side authority for every stored verdict. The
// caller supplies the tree whose sidecar may judge its rows; an unreadable sidecar
// returns no dismissals and a note, so every check row fails closed: it remains
// blocking unless a readable sidecar for that exact tree retires it.
func (r *runner) effectiveStoredVerdict(tree string, verdict domain.Verdict) (domain.Verdict, domain.Dismissals, string) {
	retired, note := r.dismissedRows(tree)
	return domain.EffectiveVerdict(verdict, retired), retired, note
}

// reconcileCheckFindings applies the current measurement to predecessor evidence.
// A measured pass retires a stale failure and a measured failure replaces it with
// the tool's current row. Blocked, broken, timed-out and unknown states did not
// produce a complete measurement: they may add their own row, but they preserve
// every predecessor row for that tool. Dismissal authority is tree-scoped above.
func (r *runner) reconcileCheckFindings(tree string, findings, rows []domain.Finding, declared []domain.Check, results []domain.CheckResult) ([]domain.Finding, []domain.Finding, string) {
	findings, rows, note := r.authoritativeCheckRows(tree, findings, rows)
	if len(declared) == 0 {
		return findings, rows, note
	}

	names := make(map[string]bool, len(declared))
	for _, check := range declared {
		names[strings.ToLower(strings.TrimSpace(check.Name))] = true
	}
	states := make(map[string]domain.CheckStatus, len(results))
	for _, result := range results {
		states[strings.ToLower(strings.TrimSpace(result.Name))] = result.Status
	}

	kept := make([]domain.Finding, 0, len(findings)+len(rows))
	for _, finding := range findings {
		name := strings.ToLower(strings.TrimSpace(finding.Check))
		if !names[name] {
			kept = append(kept, finding)
			continue
		}
		status, measured := states[name]
		if !measured || !status.Measured() {
			kept = append(kept, finding)
		}
	}
	for _, row := range rows {
		if slices.ContainsFunc(kept, func(existing domain.Finding) bool {
			return sameCheckRow(existing, row)
		}) {
			continue
		}
		kept = append(kept, row)
	}
	return kept, rows, note
}

// sameCheckRow compares the complete deterministic evidence, including severity
// and causal status. An unmeasured WARNING must not deduplicate a synthetic
// BLOCKER for missing approval merely because both name the same tool.
func sameCheckRow(left, right domain.Finding) bool {
	return findingKey(left) == findingKey(right) && left.Why == right.Why &&
		left.Causal == right.Causal && left.Evidence == right.Evidence &&
		left.Status == right.Status && left.Reason == right.Reason
}

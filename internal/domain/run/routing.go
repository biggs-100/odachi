package run

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Phase is the organic-driven-development phase the work is in. The domain
// records the phase; moving between phases is prompt policy, not a mechanical
// transition, so no command here advances it.
type Phase string

const (
	// PhaseAuthorize establishes whether the work is authorized.
	PhaseAuthorize Phase = "authorize"
	// PhaseExplore reads enough of the code and requirements to decide.
	PhaseExplore Phase = "explore"
	// PhaseResolve recommends research or asks the one decision that blocks.
	PhaseResolve Phase = "resolve"
	// PhaseClassify decides small or substantial and the route.
	PhaseClassify Phase = "classify"
	// PhaseTrack writes the durable plan when resumability needs it.
	PhaseTrack Phase = "track"
	// PhaseImplement runs the work.
	PhaseImplement Phase = "implement"
	// PhaseClose reports evidence and the next step.
	PhaseClose Phase = "close"
)

// Valid reports whether the phase is in the closed vocabulary.
func (phase Phase) Valid() bool {
	switch phase {
	case PhaseAuthorize, PhaseExplore, PhaseResolve, PhaseClassify, PhaseTrack,
		PhaseImplement, PhaseClose:
		return true
	default:
		return false
	}
}

func (phase Phase) rank() int {
	switch phase {
	case PhaseAuthorize:
		return 0
	case PhaseExplore:
		return 1
	case PhaseResolve:
		return 2
	case PhaseClassify:
		return 3
	case PhaseTrack:
		return 4
	case PhaseImplement:
		return 5
	case PhaseClose:
		return 6
	default:
		return -1
	}
}

// Risk is one of the six blast-radius items the routing records as a fact. The
// containment judgment is prompt policy; the domain records what was named.
type Risk string

const (
	RiskData        Risk = "data"
	RiskSecurity    Risk = "security"
	RiskContract    Risk = "contract"
	RiskConcurrency Risk = "concurrency"
	RiskDelivery    Risk = "delivery"
	RiskNoTest      Risk = "no-test"
)

// Valid reports whether the risk is in the closed vocabulary.
func (risk Risk) Valid() bool {
	switch risk {
	case RiskData, RiskSecurity, RiskContract, RiskConcurrency, RiskDelivery, RiskNoTest:
		return true
	default:
		return false
	}
}

// maxEvidenceValue bounds one recorded evidence number. The values are
// approximate counts, not a measurement to trust to the unit.
const maxEvidenceValue = 1_000_000

// Evidence is the bounded evidence the routing consumed: calls and lookups
// spent, and approximate output and context tokens. It is a fact, not a budget
// decision; prompt policy compares it with the inline budget and backstop.
type Evidence struct {
	Calls   int
	Lookups int
	Output  int
	Context int
}

// Validate refuses a negative or absurd evidence number.
func (e Evidence) Validate() error {
	fields := [...]struct {
		name  string
		value int
	}{
		{"calls", e.Calls},
		{"lookups", e.Lookups},
		{"output", e.Output},
		{"context", e.Context},
	}
	for _, field := range fields {
		if field.value < 0 || field.value > maxEvidenceValue {
			return fmt.Errorf("%s %d is outside 0..%d", field.name, field.value, maxEvidenceValue)
		}
	}
	return nil
}

// Reason is the named trigger for a delegation. The vocabulary is closed on
// purpose: file count, changed-line count, price and perceived complexity are
// not reasons and have no field.
type Reason string

const (
	// ReasonMappingExploration launches a read-only explorer.
	ReasonMappingExploration Reason = "mapping-exploration"
	// ReasonIndependentParallelism launches writers whose surfaces are disjoint.
	ReasonIndependentParallelism Reason = "independent-parallelism"
	// ReasonContextBackstop launches work because the parent context is full.
	ReasonContextBackstop Reason = "context-backstop"
	// ReasonPerActionVerification launches one read-only review or verification.
	ReasonPerActionVerification Reason = "per-action-verification-review"
	// ReasonBoundedStep launches a writer for an ordinary sequential step
	// handed over bounded, neither parallel nor emergency.
	ReasonBoundedStep Reason = "bounded-step"
)

// Valid reports whether the reason is in the closed vocabulary.
func (reason Reason) Valid() bool {
	switch reason {
	case ReasonMappingExploration, ReasonIndependentParallelism,
		ReasonContextBackstop, ReasonPerActionVerification, ReasonBoundedStep:
		return true
	default:
		return false
	}
}

// writer reports whether the reason may launch a writer. Only independent
// parallelism, the long-session context backstop and an ordinary sequential
// bounded step may.
func (reason Reason) writer() bool {
	return reason == ReasonIndependentParallelism || reason == ReasonContextBackstop || reason == ReasonBoundedStep
}

// RouteKind is how the work runs.
type RouteKind string

const (
	// RouteInline keeps the work in the parent.
	RouteInline RouteKind = "inline"
	// RouteDelegated hands the work to a named role under a mission.
	RouteDelegated RouteKind = "delegated"
)

// Valid reports whether the route kind is in the closed vocabulary.
func (kind RouteKind) Valid() bool {
	switch kind {
	case RouteInline, RouteDelegated:
		return true
	default:
		return false
	}
}

// Route is the recorded route and its trigger evidence. An inline route names
// the evidence that kept the work small; a delegated route names the reason,
// the named trigger and the mission the actor receives.
type Route struct {
	Kind    RouteKind
	Reason  Reason
	Trigger string
	Mission *Mission
}

// Validate checks one route against the closed reason vocabulary, the trigger
// evidence every route names and the mission a delegated route carries. It is
// the one contract the CLI and the coordinator share: a delegation the CLI
// prints must be a delegation the run accepts.
func (route Route) Validate() error {
	if !route.Kind.Valid() {
		return fmt.Errorf("%w: route %q", ErrInvalidRouting, route.Kind)
	}
	if err := canonicalReason(route.Trigger); err != nil {
		return fmt.Errorf("%w: trigger evidence: %w", ErrInvalidRouting, err)
	}

	switch route.Kind {
	case RouteInline:
		if route.Reason != "" || route.Mission != nil {
			return fmt.Errorf("%w: an inline route carries a delegation", ErrInvalidRouting)
		}
	case RouteDelegated:
		if route.Mission == nil {
			return fmt.Errorf("%w: a delegated route carries a mission", ErrInvalidMission)
		}
		if err := route.Mission.Validate(); err != nil {
			return err
		}
		if route.Mission.Role == RoleWorker && !route.Reason.writer() {
			return fmt.Errorf("%w: a writer needs %s, %s or %s, not %q", ErrWriterReasonRequired, ReasonIndependentParallelism, ReasonContextBackstop, ReasonBoundedStep, route.Reason)
		}
		if !route.Reason.Valid() {
			return fmt.Errorf("%w: reason %q", ErrInvalidRouting, route.Reason)
		}
		switch route.Reason {
		case ReasonMappingExploration:
			if route.Mission.Role != RoleExplorer {
				return fmt.Errorf("%w: mapping launches a read-only explorer, not %s", ErrInvalidMission, route.Mission.Role)
			}
		case ReasonPerActionVerification:
			if route.Mission.Role != RoleReviewer && route.Mission.Role != RoleVerifier {
				return fmt.Errorf("%w: %s launches a reviewer or verifier, not %s", ErrInvalidMission, route.Reason, route.Mission.Role)
			}
		case ReasonBoundedStep:
			if route.Mission.Role != RoleWorker {
				return fmt.Errorf("%w: %s launches a writer, not %s", ErrInvalidMission, route.Reason, route.Mission.Role)
			}
		}
	}
	return nil
}

// MaxReturnBound is the largest approximate return a mission may ask for.
const MaxReturnBound = 8192

// Permissions is what a mission's role may do. It is derived from the role and
// never supplied: a read-only role cannot claim edit rights, and no role may
// delegate.
type Permissions struct {
	ReadOnly    bool
	MayEdit     bool
	MayRun      bool
	MayDelegate bool
}

// Permissions returns the permissions the role carries.
func (role Role) Permissions() Permissions {
	if role == RoleWorker {
		return Permissions{MayEdit: true, MayRun: true}
	}
	return Permissions{ReadOnly: true, MayRun: true}
}

// Permissions returns the permissions the mission's role carries.
func (m Mission) Permissions() Permissions { return m.Role.Permissions() }

// Mission is the mechanical contract one delegated actor receives: its role,
// the exact repository-relative surfaces it may touch, the verification
// commands it runs, the resolved skill paths it loads and the approximate
// return bound. Whether the work is understood or resumable is prompt policy
// and lives on Routing, not here.
type Mission struct {
	Role        Role
	Surfaces    []string
	Commands    []string
	Skills      []string
	ReturnBound int
}

// Validate refuses a mission a worker could not execute as written. It checks
// only the mission's shape; Run.Validate (through Authorize) is the narrowing
// point that refuses any surface or command not present in Authority.
func (m Mission) Validate() error {
	if !m.Role.Valid() {
		return fmt.Errorf("%w: role %q", ErrInvalidMission, m.Role)
	}
	if len(m.Surfaces) == 0 {
		return fmt.Errorf("%w: no exact surface", ErrInvalidMission)
	}
	seenSurfaces := make([]string, 0, len(m.Surfaces))
	for i, surface := range m.Surfaces {
		if err := canonicalMissionSurface(surface); err != nil {
			return fmt.Errorf("%w: surface %d: %w", ErrInvalidMission, i, err)
		}
		normalized := NormalizedSurface(surface)
		if slices.Contains(seenSurfaces, normalized) {
			return fmt.Errorf("%w: surface %q appears twice", ErrInvalidMission, surface)
		}
		seenSurfaces = append(seenSurfaces, normalized)
	}
	if len(m.Commands) == 0 {
		return fmt.Errorf("%w: no verification command", ErrInvalidMission)
	}
	for i, command := range m.Commands {
		if err := canonicalCommandText(command); err != nil {
			return fmt.Errorf("%w: command %d: %w", ErrInvalidMission, i, err)
		}
		if slices.Contains(m.Commands[:i], command) {
			return fmt.Errorf("%w: command %q appears twice", ErrInvalidMission, command)
		}
	}
	if len(m.Skills) == 0 {
		return fmt.Errorf("%w: no resolved skill", ErrInvalidMission)
	}
	for i, skill := range m.Skills {
		if err := canonicalSkillPath(skill); err != nil {
			return fmt.Errorf("%w: skill %d: %w", ErrInvalidMission, i, err)
		}
		if slices.Contains(m.Skills[:i], skill) {
			return fmt.Errorf("%w: skill %q appears twice", ErrInvalidMission, skill)
		}
	}
	if m.ReturnBound <= 0 || m.ReturnBound > MaxReturnBound {
		return fmt.Errorf("%w: return bound %d is outside 1..%d", ErrInvalidMission, m.ReturnBound, MaxReturnBound)
	}
	return nil
}

// clone owns every slice a caller could still be holding.
func (m Mission) clone() Mission {
	next := m
	next.Surfaces = slices.Clone(m.Surfaces)
	next.Commands = slices.Clone(m.Commands)
	next.Skills = slices.Clone(m.Skills)
	return next
}

// same reports whether two missions describe the same contract. The order of
// each list is part of it: a mission is a written contract, not a set.
func (m Mission) same(other Mission) bool {
	return m.Role == other.Role &&
		m.ReturnBound == other.ReturnBound &&
		equalSurfaces(m.Surfaces, other.Surfaces) &&
		slices.Equal(m.Commands, other.Commands) &&
		slices.Equal(m.Skills, other.Skills)
}

// Routing is the organic-delegation record of one run: the ODD phase, the
// evidence spent, the understanding and resumability facts, any pending human
// decision, the named risks and the inline or delegated route with its
// evidence.
type Routing struct {
	Phase           Phase
	Evidence        Evidence
	Understood      bool
	ContainedRisk   bool
	Resumable       bool
	PendingDecision bool
	Risks           []Risk
	Route           Route
}

// Small reports the classification that stays inline: understood, contained
// risk and resumable. A pending decision is never small, because it blocks
// implementation.
func (r Routing) Small() bool {
	return r.Understood && r.ContainedRisk && r.Resumable && !r.PendingDecision
}

// HasWriterDelegation reports whether the route names a valid writer mission.
func (r Routing) HasWriterDelegation() bool {
	return r.Route.Kind == RouteDelegated &&
		r.Route.Mission != nil &&
		r.Route.Mission.Role == RoleWorker &&
		r.Route.Reason.writer()
}

// Validate checks the routing facts and the mechanical consequences the
// domain can enforce: small work stays inline, a non-resumable classification
// requires the tracking phase, a pending decision cannot sit in implementation,
// and a delegated route carries a valid reason and mission.
func (r Routing) Validate() error {
	if !r.Phase.Valid() {
		return fmt.Errorf("%w: phase %q", ErrInvalidRouting, r.Phase)
	}
	if err := r.Evidence.Validate(); err != nil {
		return fmt.Errorf("%w: evidence: %w", ErrInvalidRouting, err)
	}
	for i, risk := range r.Risks {
		if !risk.Valid() {
			return fmt.Errorf("%w: risk %q", ErrInvalidRouting, risk)
		}
		if slices.Contains(r.Risks[:i], risk) {
			return fmt.Errorf("%w: risk %q appears twice", ErrInvalidRouting, risk)
		}
	}
	if err := r.Route.Validate(); err != nil {
		return err
	}
	if r.Small() && r.Route.Kind != RouteInline {
		return fmt.Errorf("%w: understood, contained and resumable work stays inline", ErrSmallWorkDelegated)
	}
	if !r.Resumable && r.Phase.rank() < PhaseTrack.rank() {
		return fmt.Errorf("%w: a non-resumable classification needs the %s phase", ErrTrackingRequired, PhaseTrack)
	}
	if r.PendingDecision && r.Phase.rank() >= PhaseImplement.rank() {
		return fmt.Errorf("%w: the %s phase cannot start with a pending human decision", ErrPendingDecision, r.Phase)
	}
	return nil
}

// clone owns every slice a caller could still be holding.
func (r Routing) clone() Routing {
	next := r
	next.Risks = slices.Clone(r.Risks)
	if r.Route.Mission != nil {
		mission := r.Route.Mission.clone()
		next.Route.Mission = &mission
	}
	return next
}

// Directory surfaces: the lease fences a surface itself and everything below
// surface+"/", so the directory form it honors is a clean repository-relative
// path named as a tree - with a trailing slash ("src/domain/") or bare with
// no file-looking suffix ("src/domain", no dot in the last segment). Delegate
// validation accepts exactly that grammar minus globs, and NormalizedSurface
// strips the one trailing slash: the trimmed spelling is the storage form
// the lease prefix match, the authority check and the grant binding read.
func canonicalMissionSurface(value string) error {
	if strings.ContainsAny(value, "*?[{}]") {
		return fmt.Errorf("surface %q is a glob, not an exact path: name a file exactly, or name a directory with a trailing slash (src/domain/) for any path under it", value)
	}
	if err := canonicalRepoPath(NormalizedSurface(value)); err != nil {
		return err
	}
	return nil
}

// NormalizedSurface returns the storage spelling of a surface: one trailing
// slash stripped, every other byte unchanged.
func NormalizedSurface(value string) string {
	return strings.TrimSuffix(value, "/")
}

// IsDirectorySurface reports whether a surface names a tree under the lease
// rule: spelled with a trailing slash, or with no file-looking suffix.
func IsDirectorySurface(value string) bool {
	trimmed := NormalizedSurface(value)
	if trimmed == "" {
		return false
	}
	if strings.HasSuffix(value, "/") {
		return true
	}
	final := trimmed[strings.LastIndex(trimmed, "/")+1:]
	return !strings.Contains(final, ".")
}

// equalSurfaces compares two surface lists in their normalized spelling, so
// "src/domain/" and "src/domain" are the same surface.
func equalSurfaces(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if NormalizedSurface(left[i]) != NormalizedSurface(right[i]) {
			return false
		}
	}
	return true
}

// containsSurface reports whether list names surface, in either spelling.
func containsSurface(list []string, surface string) bool {
	normalized := NormalizedSurface(surface)
	for _, candidate := range list {
		if NormalizedSurface(candidate) == normalized {
			return true
		}
	}
	return false
}

// canonicalSkillPath accepts a resolved SKILL.md path, absolute or
// repository-relative, with a directory and a clean spelling.
func canonicalSkillPath(value string) error {
	if value == "" || len(value) > 1024 {
		return fmt.Errorf("skill path %q is empty or too long", value)
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("skill path %q is not UTF-8", value)
	}
	if strings.TrimSpace(value) != value {
		return fmt.Errorf("skill path %q carries surrounding whitespace", value)
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return fmt.Errorf("skill path %q carries a control character", value)
		}
	}
	normalized := strings.ReplaceAll(value, "\\", "/")
	if path.Clean(normalized) != normalized {
		return fmt.Errorf("skill path %q is not a clean path", value)
	}
	if !strings.HasSuffix(normalized, "/SKILL.md") {
		return fmt.Errorf("skill path %q is not a resolved SKILL.md file", value)
	}
	return nil
}

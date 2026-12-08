package main

// cliBridge keeps the names the rest of cmd/odachi still uses while the CLI
// moves into internal/cli one group at a time (0454). An entry disappears when
// its last caller moves, and the file goes with it.

import "github.com/biggs-100/odachi/internal/cli"

const (
	runActionStatus = cli.RunActionStatus
)

type (
	osFiles         = cli.Files
	osHome          = cli.Home
	gitRepo         = cli.Git
	osShell         = cli.Shell
	hostModel       = cli.HostModel
	reviewModeCodec = cli.ReviewModeCodec
	agentSelection  = cli.AgentSelection
	stagedModeFiles = cli.StagedModeFiles
	storeGrowth     = cli.StoreGrowth
	writtenProfile  = cli.WrittenProfile
	reviewDefault   = cli.ReviewDefault
	outcome         = cli.Outcome
	reviewLenses    = cli.ReviewLenses
	stringList      = cli.StringList
	osLock          = cli.Lock
	runGit          = cli.RunGit
	runFreshHandle  = cli.RunFreshHandle
	runLeaseCloser  = cli.RunLeaseCloser
)

var (
	verbCatalog               = cli.VerbCatalog
	storeRoot                 = cli.StoreRoot
	disk                      = cli.Disk
	ensureHistory             = cli.EnsureHistory
	repositoryLives           = cli.RepositoryLives
	hookExe                   = cli.HookExe
	pathMissing               = cli.PathMissing
	storedAgents              = cli.StoredAgents
	cleanLimits               = cli.CleanLimits
	loadProfile               = cli.LoadProfile
	currentProfile            = cli.CurrentProfile
	runInputStop              = cli.RunInputStop
	loadGlobalProfile         = cli.LoadGlobalProfile
	saveGlobalProfile         = cli.SaveGlobalProfile
	voiceScopeFor             = cli.VoiceScopeFor
	resolveProfile            = cli.ResolveProfile
	craftPath                 = cli.CraftPath
	craftPaths                = cli.CraftPaths
	craftNames                = cli.CraftNames
	craftList                 = cli.CraftList
	availableCommands         = cli.AvailableCommands
	featureNumber             = cli.FeatureNumber
	oneLine                   = cli.OneLine
	usage                     = cli.Usage
	reportOutcome             = cli.ReportOutcome
	voiceLines                = cli.VoiceLines
	voiceLine                 = cli.VoiceLine
	officeLine                = cli.OfficeLine
	officeCheckLine           = cli.OfficeCheckLine
	officeCheckLines          = cli.OfficeCheckLines
	officeLines               = cli.OfficeLines
	runDesign                 = cli.RunDesign
	runDoctor                 = cli.RunDoctor
	runBench                  = cli.RunBench
	runEvidence               = cli.RunEvidence
	designSources             = cli.DesignSources
	payload                   = cli.Payload
	runSkills                 = cli.RunSkills
	runSkill                  = cli.RunSkill
	runRole                   = cli.RunRole
	runPack                   = cli.RunPack
	runVerify                 = cli.RunVerify
	reportSkills              = cli.ReportSkills
	reportBench               = cli.ReportBench
	runDelegate               = cli.RunDelegate
	runRun                    = cli.RunRun
	runDispatchWithBoundaries = cli.RunDispatchWithBoundaries
	runFutureActions          = cli.RunFutureActions
	delegateReasonHelp        = cli.DelegateReasonHelp
	runDispatchUsageLine      = cli.RunDispatchUsageLine
	runActionDispatch         = cli.RunActionDispatch
)

// version lives in main because goreleaser injects it there; the CLI package
// reads it through this one assignment instead of keeping a second copy that
// ldflags would never reach.
func init() { cli.Version = version }

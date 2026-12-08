package main

// cliBridge keeps the names cmd/odachi's tests still use while their subjects
// live in internal/cli (0454). Every entry here has a caller: the `unused`
// linter is what keeps this list honest, and an entry leaves with its last test.

import "github.com/biggs-100/odachi/internal/cli"

type (
	gitRepo         = cli.Git
	osLock          = cli.Lock
	osFiles         = cli.Files
	agentSelection  = cli.AgentSelection
	stagedModeFiles = cli.StagedModeFiles
	outcome         = cli.Outcome
	runGit          = cli.RunGit
	runFreshHandle  = cli.RunFreshHandle
	runLeaseCloser  = cli.RunLeaseCloser
)

var (
	runDispatchWithBoundaries = cli.RunDispatchWithBoundaries
	usage                     = cli.Usage
	resolveProfile            = cli.ResolveProfile
	reportCheck               = cli.ReportCheck
	saveGlobalProfile         = cli.SaveGlobalProfile
	featureNumber             = cli.FeatureNumber
	runFutureActions          = cli.RunFutureActions
	loadGlobalProfile         = cli.LoadGlobalProfile
	verbCatalog               = cli.VerbCatalog
	reportOutcome             = cli.ReportOutcome
	reportInit                = cli.ReportInit
	runActionDispatch         = cli.RunActionDispatch
	runActionStatus           = cli.RunActionStatus
	runDispatchUsageLine      = cli.RunDispatchUsageLine
	designSources             = cli.DesignSources
	runInputStop              = cli.RunInputStop
	runRun                    = cli.RunRun
	delegateReasonHelp        = cli.DelegateReasonHelp
	reportReview              = cli.ReportReview
)

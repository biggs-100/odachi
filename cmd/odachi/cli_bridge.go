package main

// cliBridge keeps the names the rest of cmd/odachi still uses while the CLI
// moves into internal/cli one group at a time (0454). An entry disappears when
// its last caller moves, and the file goes with it.

import "github.com/biggs-100/odachi/internal/cli"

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
)

var (
	verbCatalog = cli.VerbCatalog

	storeRoot         = cli.StoreRoot
	disk              = cli.Disk
	ensureHistory     = cli.EnsureHistory
	repositoryLives   = cli.RepositoryLives
	hookExe           = cli.HookExe
	pathMissing       = cli.PathMissing
	storedAgents      = cli.StoredAgents
	cleanLimits       = cli.CleanLimits
	loadProfile       = cli.LoadProfile
	currentProfile    = cli.CurrentProfile
	runInputStop      = cli.RunInputStop
	loadGlobalProfile = cli.LoadGlobalProfile
	saveGlobalProfile = cli.SaveGlobalProfile
	voiceScopeFor     = cli.VoiceScopeFor
	resolveProfile    = cli.ResolveProfile
	craftPath         = cli.CraftPath
	craftPaths        = cli.CraftPaths
	craftNames        = cli.CraftNames
	craftList         = cli.CraftList
	availableCommands = cli.AvailableCommands
	featureNumber     = cli.FeatureNumber
	oneLine           = cli.OneLine
)

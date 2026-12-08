package cli

// Version is the release identifier the binary reports. cmd/odachi sets it once
// from main.version, the variable goreleaser injects with
// -ldflags -X main.version=<tag>; a plain go build leaves it "dev".
var Version = "dev"

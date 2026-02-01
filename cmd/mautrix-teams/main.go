package main

import (
	"maunium.net/go/mautrix/bridgev2/matrix/mxmain"

	"go.mau.fi/mautrix-whatsapp/pkg/teamsconnector"
)

// These are filled at build time with the -X linker flag.
var (
	Tag       = "unknown"
	Commit    = "unknown"
	BuildTime = "unknown"
)

var c = &teamsconnector.TeamsConnector{}
var m = mxmain.BridgeMain{
	Name:        "mautrix-teams",
	URL:         "https://github.com/your-org/mautrix-teams",
	Description: "A Matrix–Microsoft Teams bridge (MVP).",
	Version:     "0.0.1",
	Connector:   c,
}

func main() {
	m.InitVersion(Tag, Commit, BuildTime)
	m.Run()
}

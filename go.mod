module github.com/thisnick/agent-gm

// Pinned libgm with the bounded passive-session extension described in
// third_party/mautrix-gmessages/AGENT_GM_PATCHES.md.
replace go.mau.fi/mautrix-gmessages => ./third_party/mautrix-gmessages

go 1.26.0

toolchain go1.27.0

require (
	github.com/coder/websocket v1.8.16
	github.com/google/uuid v1.6.0
	github.com/modelcontextprotocol/go-sdk v1.7.0
	github.com/rs/zerolog v1.35.1
	go.mau.fi/mautrix-gmessages v0.2612.1-0.20261222153721-9c9295b99c3d
	go.mau.fi/util v0.12.1-0.20261216160501-f1666fa6a536
	golang.org/x/crypto v0.62.0
	golang.org/x/oauth2 v0.35.0
	golang.org/x/text v0.45.0
	google.golang.org/protobuf v1.36.12
	modernc.org/sqlite v1.58.0
)

require (
	github.com/dustin/go-humanize v1.0.1 // indirect
	github.com/google/jsonschema-go v0.4.3 // indirect
	github.com/mattn/go-colorable v0.1.14 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.0.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/segmentio/asm v1.1.3 // indirect
	github.com/segmentio/encoding v0.5.4 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	golang.org/x/exp v0.0.0-20261214193729-c46b427933ef // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/time v0.15.0 // indirect
	modernc.org/libc v1.75.6 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
)

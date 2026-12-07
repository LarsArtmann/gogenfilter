// facts.cue — extracted from code by `io-surface init`.
//
// Mechanical file: regenerate with `io-surface init --force` after an
// I/O-adding change; never hand-edit locations. Judgment lives in claims.cue.
package io_surface

audit: {
	commit: "0515399-dirty"
	date:   "2026-12-07"
	claims: 9
	method: "io-surface extract (AST, stdlib-only)"
}

enforcement: "gate"

scope: {
	in: [
		"file system (reads, writes, embeds)",
		"databases (SQLite/engine handles)",
		"network listeners",
		"outbound network",
		"stream copies",
		"entropy",
		"subprocess / local IPC",
		"environment reads",
	]
	out: [
		"timers and tickers (scheduling)",
		"memory pooling",
		"kernel-internal I/O (epoll, page cache)",
		"process stdio (stdout/stderr — user feedback, not durable state; DECIDED 2026-11-08, TODO #49)",
	]
}

sites: {
	"cmd/gendocs.generateDetectionMDX": {
		location: [
			"cmd/gendocs/generate.go:120",
		]
		family: "file-read"
		facts: {
			call: ["os.ReadFile"]
		}
	}
	"cmd/gendocs.generateDocGo": {
		location: [
			"cmd/gendocs/generate.go:148",
		]
		family: "file-read"
		facts: {
			call: ["os.ReadFile"]
		}
	}
	"cmd/gendocs.generateGeneratorsMDX": {
		location: [
			"cmd/gendocs/generate.go:103",
		]
		family: "file-read"
		facts: {
			call: ["os.ReadFile"]
		}
	}
	"cmd/gendocs.generateReadme": {
		location: [
			"cmd/gendocs/generate.go:43",
		]
		family: "file-read"
		facts: {
			call: ["os.ReadFile"]
		}
	}
	"cmd/gendocs.writeFile": {
		location: [
			"cmd/gendocs/markdown.go:216",
			"cmd/gendocs/markdown.go:225",
			"cmd/gendocs/markdown.go:241",
			"cmd/gendocs/markdown.go:246",
			"cmd/gendocs/markdown.go:247",
		]
		family: "file-write"
		facts: {
			call: ["os.CreateTemp", "os.Remove", "os.Rename"]
		}
	}
}

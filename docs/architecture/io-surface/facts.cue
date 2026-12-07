// facts.cue — extracted from code by `io-surface init`.
//
// Mechanical file: regenerate with `io-surface init --force` after an
// I/O-adding change; never hand-edit locations. Judgment lives in claims.cue.
package io_surface

audit: {
	commit: "904e437-dirty"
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
			"cmd/gendocs/generate.go:119",
		]
		family: "file-read"
		facts: {
			call: ["os.ReadFile"]
		}
	}
	"cmd/gendocs.generateDocGo": {
		location: [
			"cmd/gendocs/generate.go:147",
		]
		family: "file-read"
		facts: {
			call: ["os.ReadFile"]
		}
	}
	"cmd/gendocs.generateGeneratorsMDX": {
		location: [
			"cmd/gendocs/generate.go:102",
		]
		family: "file-read"
		facts: {
			call: ["os.ReadFile"]
		}
	}
	"cmd/gendocs.generateReadme": {
		location: [
			"cmd/gendocs/generate.go:42",
		]
		family: "file-read"
		facts: {
			call: ["os.ReadFile"]
		}
	}
	"cmd/gendocs.writeFile": {
		location: [
			"cmd/gendocs/markdown.go:190",
			"cmd/gendocs/markdown.go:199",
			"cmd/gendocs/markdown.go:215",
			"cmd/gendocs/markdown.go:220",
			"cmd/gendocs/markdown.go:221",
		]
		family: "file-write"
		facts: {
			call: ["os.CreateTemp", "os.Remove", "os.Rename"]
		}
	}
}

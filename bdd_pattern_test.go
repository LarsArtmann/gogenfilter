package gogenfilter_test

import (
	"github.com/LarsArtmann/gogenfilter/v3"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
)

// ═══════════════════════════════════════════════════════════════════════
// PATTERN MATCHING — As a user, I want glob patterns to match file paths
// so I can include/exclude specific files from filtering.
// ═══════════════════════════════════════════════════════════════════════

var _ = ginkgo.Describe("Pattern matching", func() {
	ginkgo.DescribeTable(
		"matches patterns correctly",
		func(path, pattern string, expected bool) {
			gomega.Expect(gogenfilter.MatchPattern(path, pattern)).To(gomega.Equal(expected))
		},
		ginkgo.Entry("exact match", "file.go", "file.go", true),
		ginkgo.Entry("exact no match", "file.go", "other.go", false),
		ginkgo.Entry("wildcard match", "test.go", "*.go", true),
		ginkgo.Entry("wildcard no match by extension", "test.txt", "*.go", false),
		ginkgo.Entry("doublestar matches any depth", "a/b/c/file.go", "**/*.go", true),
		ginkgo.Entry("doublestar prefix match", "any/path/file.go", "**/file.go", true),
		ginkgo.Entry("no match on vendor", "other/file.go", "vendor/*.go", false),
		ginkgo.Entry("directory match", "pkg/sub/file.go", "pkg/**/*.go", true),
		ginkgo.Entry(
			"nested directory wildcard",
			"src/internal/util.go",
			"src/*/util.go",
			true,
		),
		ginkgo.Entry("single star does not cross separator", "a/b/file.go", "*/file.go", false),
	)
})

var _ = ginkgo.Describe("Pattern matching edge cases", func() {
	ginkgo.DescribeTable(
		"absolute paths with relative patterns",
		func(path, pattern string, expected bool) {
			gomega.Expect(gogenfilter.MatchPattern(path, pattern)).To(gomega.Equal(expected))
		},
		ginkgo.Entry("absolute path with relative pattern",
			"/home/user/project/file.go", "file.go", true),
		ginkgo.Entry("absolute path with doublestar",
			"/home/user/project/src/file.go", "**/file.go", true),
		ginkgo.Entry("absolute path with directory pattern",
			"/home/user/project/src/file.go", "src/*.go", true),
	)
})

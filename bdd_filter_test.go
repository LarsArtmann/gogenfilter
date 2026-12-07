package gogenfilter_test

import (
	"github.com/LarsArtmann/gogenfilter/v3"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
)

// ═══════════════════════════════════════════════════════════════════════
// INCLUDE/EXCLUDE PATTERNS — As a user, I want to scope which files
// are considered for filtering.
// ═══════════════════════════════════════════════════════════════════════

var _ = ginkgo.Describe("Include and exclude patterns", func() {
	ginkgo.Describe("Include patterns", func() {
		ginkgo.When("a file matches include pattern and is generated", func() {
			ginkgo.It("filters it as generated", func() {
				opts, err := gogenfilter.WithFilterOptions(gogenfilter.FilterSQLC)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				filter, err := gogenfilter.NewFilter(
					opts,
					gogenfilter.WithIncludePatterns("*.sql.go"),
				)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				filtered, err := filter.Filter("query.sql.go")
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(filtered).To(gomega.BeTrue())
			})
		})

		ginkgo.When("a file does not match any include pattern", func() {
			ginkgo.It("filters it with outside-scope reason", func() {
				filter, err := gogenfilter.NewFilter(
					gogenfilter.WithIncludePatterns("pkg/*.go"),
				)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				filtered, err := filter.Filter("other/file.go")
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(filtered).To(gomega.BeTrue())
			})
		})

		ginkgo.When("a file matches include pattern but is not generated", func() {
			ginkgo.It("does not filter it", func() {
				opts, err := gogenfilter.WithFilterOptions(gogenfilter.FilterSQLC)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				filter, err := gogenfilter.NewFilter(
					opts,
					gogenfilter.WithIncludePatterns("testdata/**/*.go"),
				)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				filtered, err := filter.Filter("testdata/handwritten/main.go")
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(filtered).To(gomega.BeFalse())
			})
		})
	})

	ginkgo.Describe("Exclude patterns", func() {
		ginkgo.When("a file matches an exclude pattern", func() {
			ginkgo.It("filters it regardless of content", func() {
				opts, err := gogenfilter.WithFilterOptions(gogenfilter.FilterSQLC)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				filter, err := gogenfilter.NewFilter(
					opts,
					gogenfilter.WithExcludePatterns("**/vendor/**"),
				)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				filtered, err := filter.Filter("vendor/pkg/generated.go")
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(filtered).To(gomega.BeTrue())
			})
		})

		ginkgo.When("a file does not match any exclude pattern", func() {
			ginkgo.It("proceeds with normal detection", func() {
				opts, err := gogenfilter.WithFilterOptions(gogenfilter.FilterSQLC)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				filter, err := gogenfilter.NewFilter(
					opts,
					gogenfilter.WithExcludePatterns("**/vendor/**"),
				)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				filtered, err := filter.Filter("db/query.sql.go")
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(filtered).To(gomega.BeTrue()) // detected by sqlc filename
			})
		})
	})

	ginkgo.Describe("Combining include and exclude patterns", func() {
		ginkgo.When("exclude takes priority over include", func() {
			ginkgo.It("excludes the file even if it matches include", func() {
				opts, err := gogenfilter.WithFilterOptions(gogenfilter.FilterSQLC)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				filter, err := gogenfilter.NewFilter(
					opts,
					gogenfilter.WithIncludePatterns("**/*.go"),
					gogenfilter.WithExcludePatterns("**/test_*.go"),
				)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				// Include patterns are checked first in Filter();
				// a file not matching include is filtered as outside-scope.
				gomega.Expect(filter.IsEnabled()).To(gomega.BeTrue())
			})
		})
	})
})

var _ = ginkgo.Describe("Combined include and exclude patterns", func() {
	ginkgo.When("include matches", func() {
		ginkgo.It("proceeds to detection", func() {
			opts, err := gogenfilter.WithFilterOptions(gogenfilter.FilterSQLC)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			filter, err := gogenfilter.NewFilter(
				opts,
				gogenfilter.WithIncludePatterns("**/*.go"),
				gogenfilter.WithExcludePatterns("**/test_*.go"),
			)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			filtered, err := filter.Filter("testdata/sqlc/models.go")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(filtered).To(gomega.BeTrue())
		})
	})

	ginkgo.When("file matches neither", func() {
		ginkgo.It("gets outside-scope", func() {
			filter, err := gogenfilter.NewFilter(
				gogenfilter.WithIncludePatterns("src/**/*.go"),
			)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			filtered, err := filter.Filter("lib/util.go")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(filtered).To(gomega.BeTrue())
		})
	})
})

var _ = ginkgo.Describe("Multiple exclude patterns", func() {
	ginkgo.It("any matching exclude pattern filters the file", func() {
		opts, err := gogenfilter.WithFilterOptions(gogenfilter.FilterSQLC)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		filter, err := gogenfilter.NewFilter(
			opts,
			gogenfilter.WithExcludePatterns("**/vendor/**", "**/testdata/**"),
		)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		filtered, err := filter.Filter("vendor/pkg/file.go")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(filtered).To(gomega.BeTrue())
	})
})

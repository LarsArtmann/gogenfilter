package gogenfilter_test

import (
	"github.com/LarsArtmann/gogenfilter/v3"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
)

// ═══════════════════════════════════════════════════════════════════════
// STRING REPRESENTATIONS — As a debugger, I want readable string output.
// ═══════════════════════════════════════════════════════════════════════

var _ = ginkgo.Describe("String representations", func() {
	ginkgo.When("Filter is disabled", func() {
		ginkgo.It("String returns 'Filter(disabled)'", func() {
			filter, err := gogenfilter.NewFilter()
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(filter.String()).To(gomega.Equal("Filter(disabled)"))
		})
	})

	ginkgo.When("Filter is enabled", func() {
		ginkgo.It("String includes options", func() {
			cfg, err := gogenfilter.WithFilterOptions(gogenfilter.FilterSQLC)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			filter, err := gogenfilter.NewFilter(cfg)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(filter.String()).To(gomega.ContainSubstring("sqlc"))
		})
	})

	ginkgo.It("FilterOption.String returns the option name", func() {
		gomega.Expect(gogenfilter.FilterSQLC.String()).To(gomega.Equal("sqlc"))
		gomega.Expect(gogenfilter.FilterAll.String()).To(gomega.Equal("all"))
	})

	ginkgo.It("FilterReason.String returns the reason name", func() {
		gomega.Expect(gogenfilter.ReasonSQLC.String()).To(gomega.Equal("sqlc"))
		gomega.Expect(gogenfilter.ReasonNotFiltered.String()).To(gomega.Equal("not-filtered"))
	})
})

var _ = ginkgo.Describe("Filter string and statistics detail", func() {
	ginkgo.When("enabled with multiple options and excludes", func() {
		ginkgo.It("String shows options and excludes", func() {
			cfg1, err := gogenfilter.WithFilterOptions(
				gogenfilter.FilterSQLC,
				gogenfilter.FilterTempl,
			)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())

			cfg2 := gogenfilter.WithExcludePatterns("vendor/**")
			filter, err := gogenfilter.NewFilter(cfg1, cfg2)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())

			s := filter.String()
			gomega.Expect(s).To(gomega.ContainSubstring("options="))
			gomega.Expect(s).To(gomega.ContainSubstring("excludes="))
		})
	})

	ginkgo.When("disabled", func() {
		ginkgo.It("String returns Filter(disabled)", func() {
			filter, err := gogenfilter.NewFilter()
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(filter.String()).To(gomega.Equal("Filter(disabled)"))
		})
	})
})

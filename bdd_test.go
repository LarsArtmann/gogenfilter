package gogenfilter_test

import (
	"errors"
	"testing"

	"github.com/LarsArtmann/gogenfilter/v3"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
)

//nolint:paralleltest // Ginkgo uses its own parallelization, not t.Parallel()
func TestGogenfilterBDD(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "gogenfilter BDD Suite")
}

var _ = ginkgo.Describe("gogenfilter", func() {
	// ═══════════════════════════════════════════════════════════════════════
	// FILTER CREATION — As a user, I want to create filters with different
	// configurations so I can control which generated code gets detected.
	// ═══════════════════════════════════════════════════════════════════════
	ginkgo.Describe("Filter creation", func() {
		ginkgo.DescribeTable(
			"enabled state depends on configuration",
			func(configs []gogenfilter.FilterConfig, expectedEnabled bool) {
				filter, err := gogenfilter.NewFilter(configs...)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(filter.IsEnabled()).To(gomega.Equal(expectedEnabled))
			},
			ginkgo.Entry("no configs → disabled",
				nil, false),
			ginkgo.Entry("WithFilterOptions(FilterAll) → enabled",
				func() []gogenfilter.FilterConfig {
					cfg, err := gogenfilter.WithFilterOptions(gogenfilter.FilterAll)
					gomega.Expect(err).NotTo(gomega.HaveOccurred())

					return []gogenfilter.FilterConfig{cfg}
				}(), true),
			ginkgo.Entry("only WithIncludePatterns → enabled",
				[]gogenfilter.FilterConfig{gogenfilter.WithIncludePatterns("**/*.go")},
				true),
			ginkgo.Entry("only WithExcludePatterns → enabled",
				[]gogenfilter.FilterConfig{gogenfilter.WithExcludePatterns("**/vendor/**")},
				true),
		)

		ginkgo.When("created with FilterAll", func() {
			var filter *gogenfilter.Filter

			ginkgo.BeforeEach(func() {
				cfg, err := gogenfilter.WithFilterOptions(gogenfilter.FilterAll)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				filter, err = gogenfilter.NewFilter(cfg)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
			})

			ginkgo.It("is enabled", func() {
				gomega.Expect(filter.IsEnabled()).To(gomega.BeTrue())
			})

			ginkgo.It("returns all 18 filter reasons", func() {
				reasons := filter.FilterReasons()
				gomega.Expect(reasons).To(gomega.HaveLen(18))
			})

			ginkgo.It("filters generated files", func() {
				filtered, err := filter.Filter("db/query.sql.go")
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(filtered).To(gomega.BeTrue())
			})
		})

		ginkgo.When("created with no options", func() {
			var filter *gogenfilter.Filter

			ginkgo.BeforeEach(func() {
				var err error

				filter, err = gogenfilter.NewFilter()
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
			})

			ginkgo.It("is not enabled", func() {
				gomega.Expect(filter.IsEnabled()).To(gomega.BeFalse())
			})

			ginkgo.It("never filters any file", func() {
				filtered, err := filter.Filter("db/query.sql.go")
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				gomega.Expect(filtered).To(gomega.BeFalse())
			})

			ginkgo.It("returns empty filter reasons", func() {
				gomega.Expect(filter.FilterReasons()).To(gomega.BeEmpty())
			})
		})

		ginkgo.When("created with selective generators", func() {
			var filter *gogenfilter.Filter

			ginkgo.BeforeEach(func() {
				cfg, err := gogenfilter.WithFilterOptions(
					gogenfilter.FilterSQLC,
					gogenfilter.FilterTempl,
				)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
				filter, err = gogenfilter.NewFilter(cfg)
				gomega.Expect(err).NotTo(gomega.HaveOccurred())
			})

			ginkgo.It("returns only selected reasons", func() {
				reasons := filter.FilterReasons()
				gomega.Expect(reasons).To(gomega.HaveLen(2))
			})
		})

		ginkgo.When("given an invalid FilterOption", func() {
			ginkgo.It("WithFilterOptions returns a FilterConfigError", func() {
				_, err := gogenfilter.WithFilterOptions(gogenfilter.FilterOption("nonexistent"))
				gomega.Expect(err).To(gomega.HaveOccurred())

				cfgErr, ok := errors.AsType[*gogenfilter.FilterConfigError](err)
				gomega.Expect(ok).To(gomega.BeTrue())
				gomega.Expect(cfgErr.Option).
					To(gomega.Equal(gogenfilter.FilterOption("nonexistent")))
			})

			ginkgo.It("supports errors.Is matching", func() {
				_, err := gogenfilter.WithFilterOptions(gogenfilter.FilterOption("nonexistent"))
				gomega.Expect(errors.Is(err, gogenfilter.ErrInvalidFilterOption)).
					To(gomega.BeTrue())
			})
		})
	})

	// ═══════════════════════════════════════════════════════════════════════
	// TYPE VALIDATION — As a library user, I want type safety for options.
	// ═══════════════════════════════════════════════════════════════════════
	ginkgo.Describe("Type validation", func() {
		ginkgo.DescribeTable(
			"FilterOption validity",
			func(opt gogenfilter.FilterOption, valid bool) {
				gomega.Expect(opt.IsValid()).To(gomega.Equal(valid))
			},
			ginkgo.Entry("sqlc is valid", gogenfilter.FilterSQLC, true),
			ginkgo.Entry("all is valid", gogenfilter.FilterAll, true),
			ginkgo.Entry("generic is valid", gogenfilter.FilterGeneric, true),
			ginkgo.Entry("empty is invalid", gogenfilter.FilterOption(""), false),
			ginkgo.Entry("unknown is invalid", gogenfilter.FilterOption("unknown"), false),
		)

		ginkgo.DescribeTable(
			"FilterReason validity",
			func(reason gogenfilter.FilterReason, valid bool) {
				gomega.Expect(reason.IsValid()).To(gomega.Equal(valid))
			},
			ginkgo.Entry("sqlc reason is valid", gogenfilter.ReasonSQLC, true),
			ginkgo.Entry("not-filtered is valid", gogenfilter.ReasonNotFiltered, true),
			ginkgo.Entry("outside-scope is valid", gogenfilter.ReasonOutsideScope, true),
			ginkgo.Entry("exclude-pattern is valid", gogenfilter.ReasonExcludePattern, true),
			ginkgo.Entry("unknown is invalid", gogenfilter.FilterReason("unknown"), false),
		)

		ginkgo.It("FilterOption.Reason returns matching FilterReason", func() {
			reason, found := gogenfilter.FilterSQLC.Reason()
			gomega.Expect(found).To(gomega.BeTrue())
			gomega.Expect(reason).To(gomega.Equal(gogenfilter.ReasonSQLC))

			reason, found = gogenfilter.FilterTempl.Reason()
			gomega.Expect(found).To(gomega.BeTrue())
			gomega.Expect(reason).To(gomega.Equal(gogenfilter.ReasonTempl))

			reason, found = gogenfilter.FilterGeneric.Reason()
			gomega.Expect(found).To(gomega.BeTrue())
			gomega.Expect(reason).To(gomega.Equal(gogenfilter.ReasonGeneric))
		})

		ginkgo.It("AllFilterOptions returns all known options", func() {
			opts := gogenfilter.AllFilterOptions()
			gomega.Expect(opts).To(gomega.ContainElement(gogenfilter.FilterAll))
			gomega.Expect(opts).To(gomega.ContainElement(gogenfilter.FilterSQLC))
			gomega.Expect(opts).To(gomega.ContainElement(gogenfilter.FilterGeneric))
		})

		ginkgo.It("AllFilterReasons includes special reasons", func() {
			reasons := gogenfilter.AllFilterReasons()
			gomega.Expect(reasons).To(gomega.ContainElement(gogenfilter.ReasonNotFiltered))
			gomega.Expect(reasons).To(gomega.ContainElement(gogenfilter.ReasonOutsideScope))
			gomega.Expect(reasons).To(gomega.ContainElement(gogenfilter.ReasonExcludePattern))
		})
	})
})

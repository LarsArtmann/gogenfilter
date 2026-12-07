package gogenfilter_test

import (
	"github.com/LarsArtmann/gogenfilter/v3"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
)

var _ = ginkgo.Describe("gogenfilter extended", func() {
	ginkgo.Describe("Nil config safety", func() {
		ginkgo.It("NewFilter skips nil FilterConfig values", func() {
			filter, err := gogenfilter.NewFilter(nil, nil)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(filter.IsEnabled()).To(gomega.BeFalse())
		})

		ginkgo.It("NewFilter still applies valid configs after nils", func() {
			cfg, err := gogenfilter.WithFilterOptions(gogenfilter.FilterSQLC)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			filter, err := gogenfilter.NewFilter(nil, cfg, nil)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(filter.IsEnabled()).To(gomega.BeTrue())
		})
	})

	ginkgo.Describe("Options and reasons enumeration", func() {
		ginkgo.It("AllFilterOptions includes all known options", func() {
			opts := gogenfilter.AllFilterOptions()
			gomega.Expect(opts).To(gomega.ContainElement(gogenfilter.FilterAll))
			gomega.Expect(opts).To(gomega.ContainElement(gogenfilter.FilterGeneric))
			gomega.Expect(opts).To(gomega.ContainElement(gogenfilter.FilterSQLC))
			gomega.Expect(len(opts)).To(gomega.BeNumerically(">=", 12))
		})

		ginkgo.It("AllFilterReasons includes all known reasons", func() {
			reasons := gogenfilter.AllFilterReasons()
			gomega.Expect(reasons).To(gomega.ContainElement(gogenfilter.ReasonNotFiltered))
			gomega.Expect(reasons).To(gomega.ContainElement(gogenfilter.ReasonOutsideScope))
			gomega.Expect(reasons).To(gomega.ContainElement(gogenfilter.ReasonExcludePattern))
			gomega.Expect(len(reasons)).To(gomega.BeNumerically(">=", 14))
		})

		ginkgo.It("FilterOption.Reason() maps to matching FilterReason", func() {
			reason, found := gogenfilter.FilterGoEnum.Reason()
			gomega.Expect(found).To(gomega.BeTrue())
			gomega.Expect(reason).To(gomega.Equal(gogenfilter.ReasonGoEnum))

			reason, found = gogenfilter.FilterWire.Reason()
			gomega.Expect(found).To(gomega.BeTrue())
			gomega.Expect(reason).To(gomega.Equal(gogenfilter.ReasonWire))

			reason, found = gogenfilter.FilterMoq.Reason()
			gomega.Expect(found).To(gomega.BeTrue())
			gomega.Expect(reason).To(gomega.Equal(gogenfilter.ReasonMoq))

			reason, found = gogenfilter.FilterMockgen.Reason()
			gomega.Expect(found).To(gomega.BeTrue())
			gomega.Expect(reason).To(gomega.Equal(gogenfilter.ReasonMockgen))

			reason, found = gogenfilter.FilterDeepcopy.Reason()
			gomega.Expect(found).To(gomega.BeTrue())
			gomega.Expect(reason).To(gomega.Equal(gogenfilter.ReasonDeepcopy))

			reason, found = gogenfilter.FilterOapi.Reason()
			gomega.Expect(found).To(gomega.BeTrue())
			gomega.Expect(reason).To(gomega.Equal(gogenfilter.ReasonOapi))
		})
	})
})

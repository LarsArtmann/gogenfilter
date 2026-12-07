package gogenfilter_test

import (
	"errors"
	"os"

	"github.com/LarsArtmann/gogenfilter/v3"
	"github.com/LarsArtmann/gogenfilter/v3/testhelpers"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
)

// ═══════════════════════════════════════════════════════════════════════
// ERROR SYSTEM — As a user, I want clear branded errors for diagnostics.
// ═══════════════════════════════════════════════════════════════════════

var _ = ginkgo.Describe("Error system", func() {
	ginkgo.When("project root is not found", func() {
		ginkgo.It("returns a ProjectRootError with branded prefix", func() {
			_, err := gogenfilter.FindProjectRoot(
				"/nonexistent/path/12345",
				[]string{testhelpers.TestMarkerGoMod},
			)
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("[gogenfilter:"))
			gomega.Expect(err.Code).To(gomega.Equal(gogenfilter.CodeProjectRootNotFound))
		})

		ginkgo.It("supports errors.Is matching", func() {
			_, err := gogenfilter.FindProjectRoot(
				"/nonexistent/path/12345",
				[]string{testhelpers.TestMarkerGoMod},
			)
			gomega.Expect(errors.Is(err, gogenfilter.ErrProjectRootNotFound)).
				To(gomega.BeTrue())
		})
	})

	ginkgo.When("FilterConfigError occurs", func() {
		ginkgo.It("provides ErrorCode method", func() {
			err := &gogenfilter.FilterConfigError{ //nolint:exhaustruct
				Code:   gogenfilter.CodeInvalidFilterOption,
				Option: gogenfilter.FilterOption("bad"),
			}
			gomega.Expect(err.ErrorCode()).To(gomega.Equal(gogenfilter.CodeInvalidFilterOption))
		})
	})

	ginkgo.When("SQLCConfigError occurs", func() {
		ginkgo.It("includes config path in error message", func() {
			err := &gogenfilter.SQLCConfigError{ //nolint:exhaustruct
				Code:       gogenfilter.CodeSQLCConfigParse,
				ConfigPath: "sqlc.yaml",
				Operation:  gogenfilter.OpSQLCParse,
				Message:    "invalid YAML",
			}
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("sqlc.yaml"))
			gomega.Expect(err.ErrorCode()).To(gomega.Equal(gogenfilter.CodeSQLCConfigParse))
		})
	})
})

var _ = ginkgo.Describe("FindProjectRoot", func() {
	ginkgo.When("called from within a project", func() {
		ginkgo.It("finds the root by walking up", func() {
			root, err := gogenfilter.FindProjectRoot(
				".",
				[]string{"go.mod"},
			)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(root).NotTo(gomega.BeEmpty())
		})
	})

	ginkgo.When("called from a nonexistent path", func() {
		ginkgo.It("returns ProjectRootError with not-found code", func() {
			_, err := gogenfilter.FindProjectRoot(
				"/this/does/not/exist",
				[]string{"nonexistent_marker_file.txt"},
			)
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Code).To(gomega.Equal(gogenfilter.CodeProjectRootNotFound))
			gomega.Expect(err.ErrorCode()).To(gomega.Equal(gogenfilter.CodeProjectRootNotFound))
		})
	})

	ginkgo.When("ProjectRootError is created", func() {
		ginkgo.It("has branded prefix in Error()", func() {
			_, err := gogenfilter.FindProjectRoot(
				"/nonexistent/path",
				[]string{"marker.txt"},
			)
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("[gogenfilter:"))
			gomega.Expect(err.Error()).To(gomega.ContainSubstring("project root not found"))
		})
	})
})

var _ = ginkgo.Describe("FilterConfigError detail", func() {
	ginkgo.It("formats branded error message without cause", func() {
		err := &gogenfilter.FilterConfigError{ //nolint:exhaustruct
			Code:   gogenfilter.CodeInvalidFilterOption,
			Option: gogenfilter.FilterSQLC,
		}
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("[gogenfilter:"))
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("invalid_filter_option"))
	})

	ginkgo.It("formats with cause", func() {
		err := &gogenfilter.FilterConfigError{
			Code:   gogenfilter.CodeInvalidFilterOption,
			Option: gogenfilter.FilterSQLC,
			Err:    os.ErrInvalid,
		}
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("invalid argument"))
	})

	ginkgo.It("Is matches same error code", func() {
		err := &gogenfilter.FilterConfigError{ //nolint:exhaustruct
			Code: gogenfilter.CodeInvalidFilterOption,
		}
		target := &gogenfilter.FilterConfigError{ //nolint:exhaustruct
			Code: gogenfilter.CodeInvalidFilterOption,
		}
		gomega.Expect(errors.Is(err, target)).To(gomega.BeTrue())
	})

	ginkgo.It("Is does not match different error code", func() {
		err := &gogenfilter.FilterConfigError{ //nolint:exhaustruct
			Code: gogenfilter.CodeInvalidFilterOption,
		}
		target := &gogenfilter.FilterConfigError{ //nolint:exhaustruct
			Code: gogenfilter.CodeSQLCConfigRead,
		}
		gomega.Expect(errors.Is(err, target)).To(gomega.BeFalse())
	})
})

var _ = ginkgo.Describe("SQLCConfigError detail", func() {
	ginkgo.It("formats with config path and cause", func() {
		err := &gogenfilter.SQLCConfigError{
			Code:       gogenfilter.CodeSQLCConfigParse,
			ConfigPath: "sqlc.yaml",
			Operation:  gogenfilter.OpSQLCParse,
			Message:    "invalid YAML",
			Err:        os.ErrInvalid,
		}
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("sqlc.yaml"))
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("invalid YAML"))
	})

	ginkgo.It("formats with operation and message only (no path)", func() {
		err := &gogenfilter.SQLCConfigError{ //nolint:exhaustruct
			Code:      gogenfilter.CodeSQLCConfigRead,
			Operation: gogenfilter.OpSQLCRead,
			Message:   "file missing",
		}
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("sqlc_config_read"))
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("file missing"))
	})

	ginkgo.It("formats with cause (no path)", func() {
		err := &gogenfilter.SQLCConfigError{ //nolint:exhaustruct
			Code:      gogenfilter.CodeSQLCConfigParse,
			Operation: gogenfilter.OpSQLCParse,
			Message:   "bad yaml",
			Err:       os.ErrInvalid,
		}
		gomega.Expect(err.Error()).To(gomega.ContainSubstring("bad yaml"))
	})
})

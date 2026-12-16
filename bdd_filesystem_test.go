package gogenfilter_test

import (
	"io/fs"
	"testing/fstest"

	"github.com/LarsArtmann/gogenfilter/v3"
	"github.com/LarsArtmann/gogenfilter/v3/testhelpers"
	ginkgo "github.com/onsi/ginkgo/v2"
	gomega "github.com/onsi/gomega"
)

// ═══════════════════════════════════════════════════════════════════════
// FILESYSTEM INTEGRATION — As a user, I want to use fstest.MapFS
// for tests without real filesystem access.
// ═══════════════════════════════════════════════════════════════════════

var _ = ginkgo.Describe("Custom filesystem (WithFS)", func() {
	var (
		fsys    fs.FS
		filter  *gogenfilter.Filter
		testErr error
	)

	ginkgo.BeforeEach(func() {
		fsys = fstest.MapFS{
			testhelpers.DbModelsGo: &fstest.MapFile{
				Data: []byte(testhelpers.SQLCGeneratedContentTest),
			},
			testhelpers.MainGo: &fstest.MapFile{
				Data: []byte("package main\n\nfunc main() {}\n"),
			},
		}

		var cfg gogenfilter.FilterConfig

		cfg, testErr = gogenfilter.WithFilterOptions(gogenfilter.FilterSQLC)
		gomega.Expect(testErr).NotTo(gomega.HaveOccurred())
		filter, testErr = gogenfilter.NewFilter(
			cfg,
			gogenfilter.WithFS(fsys),
		)
		gomega.Expect(testErr).NotTo(gomega.HaveOccurred())
	})

	ginkgo.It("detects generated files from the custom filesystem", func() {
		filtered, err := filter.Filter("db/models.go")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(filtered).To(gomega.BeTrue())
	})

	ginkgo.It("does not filter non-generated files", func() {
		filtered, err := filter.Filter("main.go")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(filtered).To(gomega.BeFalse())
	})

	ginkgo.It("returns error for missing files", func() {
		_, err := filter.Filter("nonexistent.go")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
})

// ═══════════════════════════════════════════════════════════════════════
// REAL TESTDATA — As a user, I want the filter to detect actual
// generated files from the testdata directory.
// ═══════════════════════════════════════════════════════════════════════

var _ = ginkgo.Describe("Integration with testdata files", func() {
	var filter *gogenfilter.Filter

	ginkgo.BeforeEach(func() {
		cfg, err := gogenfilter.WithFilterOptions(gogenfilter.FilterAll)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		filter, err = gogenfilter.NewFilter(cfg)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
	})

	ginkgo.DescribeTable(
		"detects real generated files in testdata",
		func(filePath string, expectedReason gogenfilter.FilterReason) {
			filtered, err := filter.Filter("testdata/" + filePath)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(filtered).
				To(gomega.BeTrue(), "expected testdata/%s to be filtered", filePath)
		},
		ginkgo.Entry("sqlc models.go", "sqlc/models.go", gogenfilter.ReasonSQLC),
		ginkgo.Entry("templ page", "templ/page_templ.go", gogenfilter.ReasonTempl),
		ginkgo.Entry("go-enum status", "go-enum/status_enum.go", gogenfilter.ReasonGoEnum),
		ginkgo.Entry("protobuf user.pb.go", "protobuf/user.pb.go", gogenfilter.ReasonProtobuf),
		ginkgo.Entry(
			"protobuf user_grpc.pb.go",
			"protobuf/user_grpc.pb.go",
			gogenfilter.ReasonProtobuf,
		),
		ginkgo.Entry("oapi-codegen petstore", "oapi/petstore.gen.go", gogenfilter.ReasonOapi),
		ginkgo.Entry(
			"deepcopy-gen",
			"deepcopy/zz_generated.deepcopy.go",
			gogenfilter.ReasonDeepcopy,
		),
		ginkgo.Entry(
			"marker-less deepcopy-gen output",
			"deepcopy/deepcopy.go",
			gogenfilter.ReasonDeepcopy,
		),
		ginkgo.Entry(
			"kubernetes gen_swagger output",
			"swagger/types_swagger_doc_generated.go",
			gogenfilter.ReasonSwaggerDoc,
		),
		ginkgo.Entry("wire", "wire/wire_gen.go", gogenfilter.ReasonWire),
		ginkgo.Entry("moq", "moq/service_moq.go", gogenfilter.ReasonMoq),
		ginkgo.Entry("mockgen", "mockgen/service_mock.go", gogenfilter.ReasonMockgen),
		ginkgo.Entry("stringer", "stringer/priority_string.go", gogenfilter.ReasonStringer),
	)

	ginkgo.It("does not filter handwritten files", func() {
		filtered, err := filter.Filter("testdata/handwritten/main.go")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(filtered).To(gomega.BeFalse())
	})

	ginkgo.It("does not filter handwritten types.go", func() {
		filtered, err := filter.Filter("testdata/handwritten/types.go")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(filtered).To(gomega.BeFalse())
	})

	ginkgo.It("does not filter a hand-written deepcopy.go", func() {
		filtered, err := filter.Filter("testdata/handwritten/deepcopy.go")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(filtered).To(gomega.BeFalse())
	})
})

var _ = ginkgo.Describe("Custom filesystem comprehensive", func() {
	var (
		fsys   fs.FS
		filter *gogenfilter.Filter
	)

	ginkgo.BeforeEach(func() {
		fsys = fstest.MapFS{
			testhelpers.DbModelsGo: {
				Data: []byte(testhelpers.SQLCGeneratedContentTest),
			},
			"db/querier.go": {
				Data: []byte(testhelpers.SQLCGeneratedContentTest),
			},
			testhelpers.PageTemplGo: {
				Data: []byte(
					"package templ\nimport \"github.com/a-h/templ\"\nfunc Page() templ.Component { return nil }\n",
				),
			},
			testhelpers.MainGo: {Data: []byte("package main\nfunc main() {}\n")},
			"types.go":         {Data: []byte("package models\ntype User struct{}\n")},
			"vendor/pkg/f.go":  {Data: []byte("package pkg\n")},
			"deepcopy.go": {
				Data: []byte("/*\nCopyright 2017 The Kubernetes Authors.\n*/\n\npackage v1\n"),
			},
			"types_swagger_doc_generated.go": {
				Data: []byte(
					"package v1\n\n// AUTO-GENERATED FUNCTIONS START HERE. DO NOT EDIT.\n",
				),
			},
		}
		cfg, err := gogenfilter.WithFilterOptions(gogenfilter.FilterAll)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		filter, err = gogenfilter.NewFilter(cfg, gogenfilter.WithFS(fsys))
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
	})

	ginkgo.It("detects sqlc file in custom FS", func() {
		filtered, err := filter.Filter("db/models.go")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(filtered).To(gomega.BeTrue())
	})

	ginkgo.It("detects templ file in custom FS", func() {
		filtered, err := filter.Filter("page_templ.go")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(filtered).To(gomega.BeTrue())
	})

	ginkgo.It("detects a gen_swagger doc file in custom FS", func() {
		filtered, err := filter.Filter("types_swagger_doc_generated.go")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(filtered).To(gomega.BeTrue())
	})

	ginkgo.It("does not filter a deepcopy.go with zero functions", func() {
		filtered, err := filter.Filter("deepcopy.go")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(filtered).To(gomega.BeFalse())
	})

	ginkgo.It("does not filter handwritten files", func() {
		filtered, err := filter.Filter("main.go")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(filtered).To(gomega.BeFalse())
	})

	ginkgo.It("does not filter types.go", func() {
		filtered, err := filter.Filter("types.go")
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		gomega.Expect(filtered).To(gomega.BeFalse())
	})

	ginkgo.It("returns error for nonexistent file", func() {
		_, err := filter.Filter("nonexistent.go")
		gomega.Expect(err).To(gomega.HaveOccurred())
	})
})

var _ = ginkgo.Describe("Content-return APIs", func() {
	var (
		fsys   fs.FS
		filter *gogenfilter.Filter
	)

	ginkgo.BeforeEach(func() {
		fsys = fstest.MapFS{
			"db/query.sql.go": {
				Data: []byte("// Code generated by sqlc. DO NOT EDIT.\npackage db\n"),
			},
			"page_templ.go": {
				Data: []byte(
					"package templ\nimport \"github.com/a-h/templ\"\nfunc Page() templ.Component { return nil }\n",
				),
			},
			"repository.go": {
				Data: []byte("// Code generated by customgen. DO NOT EDIT.\npackage repo\n"),
			},
			"main.go": {Data: []byte("package main\nfunc main() {}\n")},
		}
		cfg, err := gogenfilter.WithFilterOptions(gogenfilter.FilterAll)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		filter, err = gogenfilter.NewFilter(cfg, gogenfilter.WithFS(fsys))
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
	})

	ginkgo.Describe("FilterWithContent", func() {
		ginkgo.It("detects generated content from pre-read bytes", func() {
			content := []byte("// Code generated by sqlc. DO NOT EDIT.\npackage db\n")
			filtered, err := filter.FilterWithContent("db/query.sql.go", content)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(filtered).To(gomega.BeTrue())
		})

		ginkgo.It("returns false for handwritten content", func() {
			content := []byte("package main\nfunc main() {}\n")
			filtered, err := filter.FilterWithContent("main.go", content)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(filtered).To(gomega.BeFalse())
		})

		ginkgo.It("works with empty content (filename-only detection)", func() {
			filtered, err := filter.FilterWithContent("db/query.sql.go", nil)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(filtered).To(gomega.BeTrue())
		})
	})

	ginkgo.Describe("FilterDetailedWithContent", func() {
		ginkgo.It("returns detailed result with reason for pre-read content", func() {
			content := []byte("// Code generated by sqlc. DO NOT EDIT.\npackage db\n")
			result, err := filter.FilterDetailedWithContent("db/query.sql.go", content)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(result.Filtered).To(gomega.BeTrue())
			gomega.Expect(result.Reason).To(gomega.Equal(gogenfilter.ReasonSQLC))
		})

		ginkgo.It("returns not-filtered for handwritten content", func() {
			content := []byte("package main\nfunc main() {}\n")
			result, err := filter.FilterDetailedWithContent("main.go", content)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(result.Filtered).To(gomega.BeFalse())
			gomega.Expect(result.Reason).To(gomega.Equal(gogenfilter.ReasonNotFiltered))
		})
	})

	ginkgo.Describe("FilterDetailedAndContent", func() {
		ginkgo.It("returns result and content when phase-2 reads the file", func() {
			result, content, err := filter.FilterDetailedAndContent("repository.go")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(result.Filtered).To(gomega.BeTrue())
			gomega.Expect(result.Reason).To(gomega.Equal(gogenfilter.ReasonGeneric))
			gomega.Expect(content).NotTo(gomega.BeNil())
			gomega.Expect(content).To(gomega.ContainSubstring("Code generated"))
		})

		ginkgo.It("returns nil content when filename matches in phase 1", func() {
			result, content, err := filter.FilterDetailedAndContent("db/query.sql.go")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(result.Filtered).To(gomega.BeTrue())
			gomega.Expect(result.Reason).To(gomega.Equal(gogenfilter.ReasonSQLC))
			gomega.Expect(content).To(gomega.BeNil())
		})

		ginkgo.It("reads content even for non-matching files (returns not-filtered)", func() {
			result, content, err := filter.FilterDetailedAndContent("main.go")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(result.Filtered).To(gomega.BeFalse())
			gomega.Expect(result.Reason).To(gomega.Equal(gogenfilter.ReasonNotFiltered))
			gomega.Expect(content).NotTo(gomega.BeNil())
			gomega.Expect(content).To(gomega.ContainSubstring("package main"))
		})
	})
})
